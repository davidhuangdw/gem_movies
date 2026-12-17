package award

import "context"

// Service defines business operations for awards.
type Service interface {
	Create(ctx context.Context, req CreateAwardRequest) (*Award, error)
	List(ctx context.Context) ([]Award, error)
	GetByID(ctx context.Context, id uint) (*Award, error)
}

type service struct {
	repo Repository
}

// NewService creates an award service.
func NewService(repo Repository) Service {
	return &service{repo: repo}
}

func (s *service) Create(ctx context.Context, req CreateAwardRequest) (*Award, error) {
	item := &Award{
		Name:      req.Name,
		Country:   req.Country,
		SourceURL: req.SourceURL,
	}
	if err := s.repo.Create(ctx, item); err != nil {
		return nil, err
	}
	return item, nil
}

func (s *service) List(ctx context.Context) ([]Award, error) {
	return s.repo.List(ctx)
}

func (s *service) GetByID(ctx context.Context, id uint) (*Award, error) {
	return s.repo.GetByID(ctx, id)
}
