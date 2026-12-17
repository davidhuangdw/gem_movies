package award

import (
	"context"

	"gorm.io/gorm"
)

// Repository defines persistence operations for awards.
type Repository interface {
	Create(ctx context.Context, a *Award) error
	List(ctx context.Context) ([]Award, error)
	GetByID(ctx context.Context, id uint) (*Award, error)
}

type gormRepo struct {
	db *gorm.DB
}

// NewRepository creates a GORM-backed award repository.
func NewRepository(db *gorm.DB) Repository {
	return &gormRepo{db: db}
}

func (r *gormRepo) Create(ctx context.Context, a *Award) error {
	return r.db.WithContext(ctx).Create(a).Error
}

func (r *gormRepo) List(ctx context.Context) ([]Award, error) {
	var items []Award
	err := r.db.WithContext(ctx).Order("id asc").Find(&items).Error
	return items, err
}

func (r *gormRepo) GetByID(ctx context.Context, id uint) (*Award, error) {
	var item Award
	if err := r.db.WithContext(ctx).First(&item, id).Error; err != nil {
		return nil, err
	}
	return &item, nil
}
