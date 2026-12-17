package crawler

import (
	"context"
	"fmt"
	"log/slog"
	"sync"
	"sync/atomic"
	"time"

	"gem_movies/internal/domain/movie"
)

// Service manages background crawl tasks.
type Service interface {
	TriggerGoldenGlobe(url string) TaskInfo
	GetTask(id string) (TaskInfo, bool)
}

type service struct {
	fetcher   Fetcher
	movieRepo movie.Repository
	seq       atomic.Uint64
	mu        sync.RWMutex
	tasks     map[string]TaskInfo
}

// NewService creates a crawler service.
func NewService(fetcher Fetcher, movieRepo movie.Repository) Service {
	return &service{
		fetcher:   fetcher,
		movieRepo: movieRepo,
		tasks:     make(map[string]TaskInfo),
	}
}

func (s *service) TriggerGoldenGlobe(url string) TaskInfo {
	if url == "" {
		url = defaultGoldenGlobeURL
	}
	id := fmt.Sprintf("task-%d", s.seq.Add(1))
	info := TaskInfo{
		ID:        id,
		Target:    url,
		State:     StatePending,
		UpdatedAt: time.Now(),
	}
	s.setTask(info)

	go s.runGoldenGlobe(id, url)
	return info
}

func (s *service) GetTask(id string) (TaskInfo, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	info, ok := s.tasks[id]
	return info, ok
}

func (s *service) setTask(info TaskInfo) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.tasks[info.ID] = info
}

func (s *service) runGoldenGlobe(id, url string) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	s.setTask(TaskInfo{ID: id, Target: url, State: StateRunning, UpdatedAt: time.Now()})

	body, err := s.fetcher.Fetch(ctx, url)
	if err != nil {
		slog.Error("crawl fetch failed", "task_id", id, "error", err)
		s.setTask(TaskInfo{ID: id, Target: url, State: StateFailed, Error: err.Error(), UpdatedAt: time.Now()})
		return
	}
	defer body.Close()

	items, err := ParseGoldenGlobeHTML(body)
	if err != nil {
		slog.Error("crawl parse failed", "task_id", id, "error", err)
		s.setTask(TaskInfo{ID: id, Target: url, State: StateFailed, Error: err.Error(), UpdatedAt: time.Now()})
		return
	}

	imported := 0
	for i := range items {
		if err := s.movieRepo.UpsertByExternalID(ctx, &items[i]); err != nil {
			slog.Warn("upsert movie failed", "task_id", id, "title", items[i].Title, "error", err)
			continue
		}
		imported++
	}

	slog.Info("crawl completed", "task_id", id, "imported", imported)
	s.setTask(TaskInfo{ID: id, Target: url, State: StateDone, Imported: imported, UpdatedAt: time.Now()})
}
