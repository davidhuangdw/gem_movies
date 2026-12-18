package award

import (
	"context"

	"gorm.io/gorm"
)

// Repository defines persistence operations for awards and nominations.
type Repository interface {
	Create(ctx context.Context, a *Award) error
	Delete(ctx context.Context, id uint) error
	EnsureByName(ctx context.Context, name, country, sourceURL string) (*Award, error)
	UpdateCountry(ctx context.Context, id uint, country string) error
	List(ctx context.Context) ([]Award, error)
	GetByID(ctx context.Context, id uint) (*Award, error)
	UpsertNomination(ctx context.Context, n *Nomination) error
	ListNominationsByAward(ctx context.Context, awardID uint, year int) ([]NominationDetail, error)
	UpsertEdition(ctx context.Context, e *AwardEdition) error
	UpdateEditionStatus(ctx context.Context, awardID uint, edition, status string) error
	ListEditionsByAward(ctx context.Context, awardID uint) ([]AwardEdition, error)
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

func (r *gormRepo) Delete(ctx context.Context, id uint) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("award_id = ?", id).Delete(&Nomination{}).Error; err != nil {
			return err
		}
		if err := tx.Where("award_id = ?", id).Delete(&AwardEdition{}).Error; err != nil {
			return err
		}
		return tx.Delete(&Award{}, id).Error
	})
}

func (r *gormRepo) EnsureByName(ctx context.Context, name, country, sourceURL string) (*Award, error) {
	var item Award
	err := r.db.WithContext(ctx).
		Where(Award{Name: name}).
		Attrs(Award{Country: country, SourceURL: sourceURL}).
		FirstOrCreate(&item).Error
	if err != nil {
		return nil, err
	}
	return &item, nil
}

func (r *gormRepo) UpsertNomination(ctx context.Context, n *Nomination) error {
	return r.db.WithContext(ctx).
		Where(Nomination{
			AwardID:  n.AwardID,
			MovieID:  n.MovieID,
			Edition:  n.Edition,
			Category: n.Category,
		}).
		Assign(Nomination{Year: n.Year, Status: n.Status}).
		FirstOrCreate(n).Error
}

func (r *gormRepo) ListNominationsByAward(ctx context.Context, awardID uint, year int) ([]NominationDetail, error) {
	var items []NominationDetail
	q := r.db.WithContext(ctx).
		Table("nominations").
		Select("nominations.*, movies.title AS movie_title, movies.poster_url, movies.rating, movies.media_type").
		Joins("LEFT JOIN movies ON movies.id = nominations.movie_id").
		Where("nominations.award_id = ?", awardID)
	if year > 0 {
		q = q.Where("nominations.year = ?", year)
	}
	err := q.Order("nominations.year desc, movies.rating desc, nominations.id asc").Scan(&items).Error
	return items, err
}

func (r *gormRepo) UpsertEdition(ctx context.Context, e *AwardEdition) error {
	return r.db.WithContext(ctx).
		Where(AwardEdition{AwardID: e.AwardID, Edition: e.Edition}).
		Assign(AwardEdition{Year: e.Year, URL: e.URL}).
		FirstOrCreate(e).Error
}

func (r *gormRepo) UpdateEditionStatus(ctx context.Context, awardID uint, edition, status string) error {
	return r.db.WithContext(ctx).
		Model(&AwardEdition{}).
		Where("award_id = ? AND edition = ?", awardID, edition).
		Update("status", status).Error
}

func (r *gormRepo) ListEditionsByAward(ctx context.Context, awardID uint) ([]AwardEdition, error) {
	var items []AwardEdition
	err := r.db.WithContext(ctx).
		Where("award_id = ?", awardID).
		Order("year desc, id desc").
		Find(&items).Error
	return items, err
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

func (r *gormRepo) UpdateCountry(ctx context.Context, id uint, country string) error {
	return r.db.WithContext(ctx).Model(&Award{}).Where("id = ? AND (country IS NULL OR country = '')", id).Update("country", country).Error
}
