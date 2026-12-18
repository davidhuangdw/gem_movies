package task

import (
	"context"

	"gorm.io/gorm"
)

// Repository persists generic tasks.
type Repository interface {
	Create(ctx context.Context, t *Task) error
	Save(ctx context.Context, t *Task) error
	GetByID(ctx context.Context, id uint) (*Task, error)
	List(ctx context.Context, f ListFilter) ([]Task, error)
}

type gormRepo struct {
	db *gorm.DB
}

// NewRepository creates a GORM-backed task repository.
func NewRepository(db *gorm.DB) Repository {
	return &gormRepo{db: db}
}

func (r *gormRepo) Create(ctx context.Context, t *Task) error {
	return r.db.WithContext(ctx).Create(t).Error
}

func (r *gormRepo) Save(ctx context.Context, t *Task) error {
	return r.db.WithContext(ctx).Save(t).Error
}

func (r *gormRepo) GetByID(ctx context.Context, id uint) (*Task, error) {
	var t Task
	if err := r.db.WithContext(ctx).First(&t, id).Error; err != nil {
		return nil, err
	}
	return &t, nil
}

func (r *gormRepo) List(ctx context.Context, f ListFilter) ([]Task, error) {
	var items []Task
	q := r.db.WithContext(ctx)
	if f.ParentID != nil {
		q = q.Where("parent_id = ?", *f.ParentID)
	} else if f.TopLevel {
		q = q.Where("parent_id IS NULL")
	}
	if f.TaskType != "" {
		q = q.Where("task_type = ?", f.TaskType)
	}
	if f.State != "" {
		q = q.Where("state = ?", f.State)
	}
	if f.AwardName != "" {
		q = q.Where("json_extract(payload, '$.award_name') = ?", f.AwardName)
	}
	err := q.Order("id desc").Limit(100).Find(&items).Error
	return items, err
}
