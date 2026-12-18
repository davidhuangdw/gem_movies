package award

import "context"

// Service defines business operations for awards.
type Service interface {
	Create(ctx context.Context, req CreateAwardRequest) (*Award, error)
	Delete(ctx context.Context, id uint) error
	List(ctx context.Context) ([]Award, error)
	GetByID(ctx context.Context, id uint) (*Award, error)
	ListNominations(ctx context.Context, awardID uint, year int) ([]NominationDetail, error)
	ListEditions(ctx context.Context, awardID uint) ([]AwardEdition, error)
}

type service struct {
	repo Repository
}

// NewService creates an award service.
func NewService(repo Repository) Service {
	return &service{repo: repo}
}

func (s *service) Create(ctx context.Context, req CreateAwardRequest) (*Award, error) {
	return s.repo.EnsureByName(ctx, req.Name, req.Country, req.SourceURL)
}

func (s *service) Delete(ctx context.Context, id uint) error {
	return s.repo.Delete(ctx, id)
}

func (s *service) List(ctx context.Context) ([]Award, error) {
	return s.repo.List(ctx)
}

func (s *service) GetByID(ctx context.Context, id uint) (*Award, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *service) ListNominations(ctx context.Context, awardID uint, year int) ([]NominationDetail, error) {
	return s.repo.ListNominationsByAward(ctx, awardID, year)
}

func (s *service) ListEditions(ctx context.Context, awardID uint) ([]AwardEdition, error) {
	return s.repo.ListEditionsByAward(ctx, awardID)
}
