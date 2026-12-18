package setting

import (
	"context"
	"os"
	"strings"
	"sync"
)

// Service manages runtime settings with an in-memory cache for fast reads.
type Service interface {
	GetDoubanCookie(ctx context.Context) string
	GetDoubanCookieStatus(ctx context.Context) DoubanCookieStatus
	SetDoubanCookie(ctx context.Context, cookie string) (DoubanCookieStatus, error)
}

type service struct {
	repo   Repository
	mu     sync.RWMutex
	cookie string
}

// NewService creates a setting service and preloads the saved Douban cookie.
func NewService(repo Repository) Service {
	s := &service{repo: repo}
	if v, err := repo.Get(context.Background(), KeyDoubanCookie); err == nil {
		s.cookie = strings.TrimSpace(v)
	}
	return s
}

func (s *service) GetDoubanCookie(_ context.Context) string {
	s.mu.RLock()
	v := s.cookie
	s.mu.RUnlock()
	if v != "" {
		return v
	}
	return strings.TrimSpace(os.Getenv("DOUBAN_COOKIE"))
}

func (s *service) GetDoubanCookieStatus(ctx context.Context) DoubanCookieStatus {
	v := s.GetDoubanCookie(ctx)
	return DoubanCookieStatus{
		Configured: v != "",
		Masked:     maskSecret(v),
	}
}

func (s *service) SetDoubanCookie(ctx context.Context, cookie string) (DoubanCookieStatus, error) {
	trimmed := strings.TrimSpace(cookie)
	if err := s.repo.Set(ctx, KeyDoubanCookie, trimmed); err != nil {
		return DoubanCookieStatus{}, err
	}
	s.mu.Lock()
	s.cookie = trimmed
	s.mu.Unlock()
	return s.GetDoubanCookieStatus(ctx), nil
}

func maskSecret(v string) string {
	if v == "" {
		return ""
	}
	if len(v) <= 12 {
		return "****"
	}
	return v[:6] + "..." + v[len(v)-6:]
}
