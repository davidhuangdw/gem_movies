package movie

import "context"

// Service defines business operations for movies.
type Service interface {
	Create(ctx context.Context, req CreateMovieRequest) (*Movie, error)
	List(ctx context.Context, mediaType string) ([]Movie, error)
	GetByID(ctx context.Context, id uint) (*Movie, error)
}

type service struct {
	repo Repository
}

// NewService creates a movie service.
func NewService(repo Repository) Service {
	return &service{repo: repo}
}

func (s *service) Create(ctx context.Context, req CreateMovieRequest) (*Movie, error) {
	mediaType := req.MediaType
	if mediaType == "" {
		mediaType = "movie"
	}
	item := &Movie{
		ExternalID: req.ExternalID,
		MediaType:  mediaType,
		Title:      req.Title,
		Year:       req.Year,
		Rating:     req.Rating,
		Tags:       req.Tags,
	}
	if err := s.repo.Create(ctx, item); err != nil {
		return nil, err
	}
	return item, nil
}

func (s *service) List(ctx context.Context, mediaType string) ([]Movie, error) {
	return s.repo.List(ctx, mediaType)
}

func (s *service) GetByID(ctx context.Context, id uint) (*Movie, error) {
	return s.repo.GetByID(ctx, id)
}
