package movie

import (
	"context"

	"gorm.io/gorm"
)

// Repository defines persistence operations for movies.
type Repository interface {
	Create(ctx context.Context, m *Movie) error
	UpsertByExternalID(ctx context.Context, m *Movie) error
	GetByExternalID(ctx context.Context, externalID string) (*Movie, error)
	List(ctx context.Context, f ListFilter) (PagedMovies, error)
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
			PosterURL: m.PosterURL,
			Year:      m.Year,
			Rating:    m.Rating,
			Tags:      m.Tags,
		}).
		FirstOrCreate(m).Error
}

func (r *gormRepo) GetByExternalID(ctx context.Context, externalID string) (*Movie, error) {
	var item Movie
	if err := r.db.WithContext(ctx).Where("external_id = ?", externalID).First(&item).Error; err != nil {
		return nil, err
	}
	return &item, nil
}

func (r *gormRepo) List(ctx context.Context, f ListFilter) (PagedMovies, error) {
	if f.Page < 1 {
		f.Page = 1
	}
	if f.PageSize < 1 || f.PageSize > 100 {
		f.PageSize = 25
	}

	q := r.db.WithContext(ctx).Model(&Movie{})
	if f.MediaType != "" {
		q = q.Where("media_type = ?", f.MediaType)
	}
	if f.Year > 0 {
		q = q.Where("year = ?", f.Year)
	}
	if f.Award != "" {
		q = q.Where(
			"EXISTS (SELECT 1 FROM nominations JOIN awards ON awards.id = nominations.award_id WHERE nominations.movie_id = movies.id AND awards.name = ?)",
			f.Award,
		)
	}
	for _, tag := range f.Tags {
		if tag != "" {
			q = q.Where("tags LIKE ?", "%"+tag+"%")
		}
	}
	if f.Search != "" {
		like := "%" + f.Search + "%"
		q = q.Where("title LIKE ? OR tags LIKE ?", like, like)
	}

	var total int64
	if err := q.Count(&total).Error; err != nil {
		return PagedMovies{}, err
	}

	orderBy := "rating desc, id asc"
	switch f.Sort {
	case "rating_asc":
		orderBy = "rating asc, id asc"
	case "year_desc":
		orderBy = "year desc, rating desc, id asc"
	case "year_asc":
		orderBy = "year asc, rating desc, id asc"
	}

	var items []Movie
	offset := (f.Page - 1) * f.PageSize
	if err := q.Order(orderBy).Limit(f.PageSize).Offset(offset).Find(&items).Error; err != nil {
		return PagedMovies{}, err
	}

	if len(items) > 0 {
		ids := make([]uint, len(items))
		for i, m := range items {
			ids[i] = m.ID
		}
		type movieAwardRow struct {
			MovieID   uint
			AwardName string
			Edition   string
			Year      int
			Category  string
		}
		var rows []movieAwardRow
		if err := r.db.WithContext(ctx).
			Table("nominations").
			Select("nominations.movie_id, awards.name AS award_name, nominations.edition, nominations.year, nominations.category").
			Joins("JOIN awards ON awards.id = nominations.award_id").
			Where("nominations.movie_id IN ?", ids).
			Scan(&rows).Error; err != nil {
			return PagedMovies{}, err
		}

		awardMap := make(map[uint][]AwardSummary)
		for _, row := range rows {
			awardMap[row.MovieID] = append(awardMap[row.MovieID], AwardSummary{
				AwardName: row.AwardName,
				Edition:   row.Edition,
				Year:      row.Year,
				Category:  row.Category,
			})
		}
		for i := range items {
			items[i].Awards = awardMap[items[i].ID]
			if items[i].Awards == nil {
				items[i].Awards = []AwardSummary{}
			}
		}
	}

	return PagedMovies{
		Items:    items,
		Total:    total,
		Page:     f.Page,
		PageSize: f.PageSize,
	}, nil
}

func (r *gormRepo) GetByID(ctx context.Context, id uint) (*Movie, error) {
	var item Movie
	if err := r.db.WithContext(ctx).First(&item, id).Error; err != nil {
		return nil, err
	}
	return &item, nil
}
