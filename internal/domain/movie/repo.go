package movie

import (
	"context"

	"gorm.io/gorm"
)

// Repository defines persistence operations for movies.
type Repository interface {
	Create(ctx context.Context, m *Movie) error
	UpsertByExternalID(ctx context.Context, m *Movie) error
	List(ctx context.Context, mediaType string) ([]Movie, error)
	GetByID(ctx context.Context, id uint) (*Movie, error)
}

type gormRepo struct {
	db *gorm.DB
}

// NewRepository creates a GORM-backed movie repository.
func NewRepository(db *gorm.DB) Repository {
	return &gormRepo{db: db}
}

func (r *gormRepo) Create(ctx context.Context, m *Movie) error {
	return r.db.WithContext(ctx).Create(m).Error
}

func (r *gormRepo) UpsertByExternalID(ctx context.Context, m *Movie) error {
	if m.ExternalID == "" {
		return r.Create(ctx, m)
	}
	return r.db.WithContext(ctx).
		Where(Movie{ExternalID: m.ExternalID}).
		Assign(Movie{
			MediaType: m.MediaType,
			Title:     m.Title,
			Year:      m.Year,
			Rating:    m.Rating,
			Tags:      m.Tags,
		}).
		FirstOrCreate(m).Error
}

func (r *gormRepo) List(ctx context.Context, mediaType string) ([]Movie, error) {
	var items []Movie
	q := r.db.WithContext(ctx)
	if mediaType != "" {
		q = q.Where("media_type = ?", mediaType)
	}
	err := q.Order("rating desc, id asc").Find(&items).Error
	return items, err
}

func (r *gormRepo) GetByID(ctx context.Context, id uint) (*Movie, error) {
	var item Movie
	if err := r.db.WithContext(ctx).First(&item, id).Error; err != nil {
		return nil, err
	}
	return &item, nil
}
