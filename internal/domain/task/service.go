package task

import (
	"context"
	"fmt"
	"log/slog"
	"sync"
	"time"
)

// Service manages a persistent, single-worker background task queue.
type Service interface {
	RegisterHandler(taskType string, fn HandlerFunc)
	Start()
	Enqueue(ctx context.Context, taskType string, payload any) (*Task, error)
	EnqueueChild(ctx context.Context, parentID uint, taskType string, payload any) (*Task, error)
	Retry(ctx context.Context, id uint) (*Task, error)
	GetByID(ctx context.Context, id uint) (*Task, error)
	List(ctx context.Context, f ListFilter) ([]Task, error)
}

type service struct {
	repo     Repository
	queue    chan uint
	mu       sync.RWMutex
	handlers map[string]HandlerFunc
	started  bool
}

// NewService creates a task service. Call RegisterHandler for each task type before Start.
func NewService(repo Repository) Service {
	return &service{
		repo:     repo,
		queue:    make(chan uint, 1024),
		handlers: make(map[string]HandlerFunc),
	}
}

func (s *service) RegisterHandler(taskType string, fn HandlerFunc) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.handlers[taskType] = fn
}

func (s *service) Start() {
	s.mu.Lock()
	if s.started {
		s.mu.Unlock()
		return
	}
	s.started = true
	s.mu.Unlock()

	go s.worker()
	go s.recoverPending()
}

func (s *service) Enqueue(ctx context.Context, taskType string, payload any) (*Task, error) {
	return s.enqueueWithParent(ctx, nil, taskType, payload)
}

func (s *service) EnqueueChild(ctx context.Context, parentID uint, taskType string, payload any) (*Task, error) {
	return s.enqueueWithParent(ctx, &parentID, taskType, payload)
}

func (s *service) enqueueWithParent(ctx context.Context, parentID *uint, taskType string, payload any) (*Task, error) {
	t := &Task{
		ParentID: parentID,
		TaskType: taskType,
		State:    StatePending,
		Payload:  MarshalJSONText(payload),
	}
	if err := s.repo.Create(ctx, t); err != nil {
		return nil, err
	}
	s.enqueueID(t.ID)
	return t, nil
}

func (s *service) Retry(ctx context.Context, id uint) (*Task, error) {
	t, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	t.State = StatePending
	t.Error = ""
	t.Result = nil
	if err := s.repo.Save(ctx, t); err != nil {
		return nil, err
	}
	s.enqueueID(t.ID)
	return t, nil
}

func (s *service) GetByID(ctx context.Context, id uint) (*Task, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *service) List(ctx context.Context, f ListFilter) ([]Task, error) {
	return s.repo.List(ctx, f)
}

func (s *service) enqueueID(id uint) {
	select {
	case s.queue <- id:
	default:
		slog.Warn("task queue full, task stays pending", "task_id", id)
	}
}

func (s *service) recoverPending() {
	tasks, err := s.repo.List(context.Background(), ListFilter{State: string(StatePending)})
	if err != nil {
		slog.Warn("recover pending tasks failed", "error", err)
		return
	}
	// List returns newest first; enqueue oldest first for FIFO execution.
	for i := len(tasks) - 1; i >= 0; i-- {
		s.enqueueID(tasks[i].ID)
	}
	if len(tasks) > 0 {
		slog.Info("recovered pending tasks", "count", len(tasks))
	}
}

func (s *service) worker() {
	for id := range s.queue {
		s.execute(id)
	}
}

func (s *service) execute(id uint) {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Minute)
	defer cancel()

	t, err := s.repo.GetByID(ctx, id)
	if err != nil {
		slog.Error("load task failed", "task_id", id, "error", err)
		return
	}

	s.mu.RLock()
	fn, ok := s.handlers[t.TaskType]
	s.mu.RUnlock()
	if !ok {
		s.fail(ctx, t, fmt.Errorf("unknown task type: %s", t.TaskType), nil)
		return
	}

	t.State = StateRunning
	_ = s.repo.Save(ctx, t)

	res, err := fn(ctx, t)
	if err != nil {
		s.fail(ctx, t, err, res)
		return
	}
	t.Result = MarshalJSONText(res)
	t.State = StateDone
	t.Error = ""
	_ = s.repo.Save(ctx, t)
}

func (s *service) fail(ctx context.Context, t *Task, err error, res any) {
	if res != nil {
		t.Result = MarshalJSONText(res)
	}
	t.State = StateFailed
	t.Error = err.Error()
	_ = s.repo.Save(ctx, t)
}
