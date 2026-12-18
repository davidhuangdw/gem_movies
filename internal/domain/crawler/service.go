package crawler

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"gem_movies/internal/domain/award"
	"gem_movies/internal/domain/movie"
	"gem_movies/internal/domain/task"
	"gem_movies/internal/infra/config"
)

// Service coordinates Douban crawling jobs executed by the generic task service.
type Service interface {
	RegisterHandlers(taskSvc task.Service)
	TriggerAwardCrawl(ctx context.Context, req CrawlAwardRequest) (*task.Task, error)
	TriggerSyncMissing(ctx context.Context) ([]*task.Task, error)
	TriggerEnrich(ctx context.Context) (*task.Task, error)
	EnrichMovie(ctx context.Context, movieID uint) (*movie.Movie, error)
}

type service struct {
	fetcher   Fetcher
	taskSvc   task.Service
	movieRepo movie.Repository
	awardRepo award.Repository
}

// NewService creates a crawler service backed by the given task service.
func NewService(fetcher Fetcher, taskSvc task.Service, movieRepo movie.Repository, awardRepo award.Repository) Service {
	return &service{
		fetcher:   fetcher,
		taskSvc:   taskSvc,
		movieRepo: movieRepo,
		awardRepo: awardRepo,
	}
}

func (s *service) RegisterHandlers(taskSvc task.Service) {
	taskSvc.RegisterHandler(TaskTypeAward, s.handleAwardCrawl)
	taskSvc.RegisterHandler(TaskTypeMovie, s.handleMovieCrawl)
	taskSvc.RegisterHandler(TaskTypeEnrich, s.handleEnrich)
}

func (s *service) TriggerAwardCrawl(ctx context.Context, req CrawlAwardRequest) (*task.Task, error) {
	skip := true
	if req.SkipExisting != nil {
		skip = *req.SkipExisting
	}
	edition := strings.TrimSpace(req.Edition)
	year := req.Year
	if preset, ok := config.AwardPresets[req.AwardName]; ok {
		if edition == "" {
			edition = preset.LatestEdition
			if year == 0 {
				year = preset.LatestYear
			}
		}
	}
	targetURL := strings.TrimSpace(req.URL)
	if targetURL == "" {
		targetURL = buildDoubanAwardURL(req.AwardName, edition)
	}
	payload := AwardTaskPayload{
		AwardName:    req.AwardName,
		Edition:      edition,
		Year:         year,
		TargetURL:    targetURL,
		SkipExisting: skip,
	}
	t, err := s.taskSvc.Enqueue(ctx, TaskTypeAward, payload)
	if err != nil {
		return nil, err
	}
	if edition != "" {
		if aw, err := s.awardRepo.EnsureByName(ctx, req.AwardName, "", targetURL); err == nil {
			_ = s.awardRepo.UpdateEditionStatus(ctx, aw.ID, edition, string(task.StateRunning))
		}
	}
	return t, nil
}

func (s *service) TriggerSyncMissing(ctx context.Context) ([]*task.Task, error) {
	var triggered []*task.Task
	for _, p := range config.AwardPresetsList {
		aw, err := s.awardRepo.EnsureByName(ctx, p.Name, p.Country, p.URLTemplate)
		if err != nil {
			continue
		}
		noms, err := s.awardRepo.ListNominationsByAward(ctx, aw.ID, 0)
		if err != nil || len(noms) > 0 {
			continue
		}
		t, err := s.TriggerAwardCrawl(ctx, CrawlAwardRequest{
			AwardName: p.Name,
			Edition:   p.LatestEdition,
			Year:      p.LatestYear,
		})
		if err == nil {
			triggered = append(triggered, t)
		}
	}
	return triggered, nil
}

func (s *service) TriggerEnrich(ctx context.Context) (*task.Task, error) {
	return s.taskSvc.Enqueue(ctx, TaskTypeEnrich, nil)
}

func (s *service) EnrichMovie(ctx context.Context, movieID uint) (*movie.Movie, error) {
	m, err := s.movieRepo.GetByID(ctx, movieID)
	if err != nil {
		return nil, err
	}
	if err := s.applySubjectDetail(ctx, m); err != nil {
		return nil, err
	}
	if err := s.movieRepo.UpsertByExternalID(ctx, m); err != nil {
		return nil, err
	}
	return m, nil
}

func (s *service) applySubjectDetail(ctx context.Context, m *movie.Movie) error {
	if m.ExternalID == "" {
		return fmt.Errorf("movie %d has no external_id", m.ID)
	}
	detailURL := fmt.Sprintf("https://movie.douban.com/subject/%s/", m.ExternalID)
	body, err := s.fetcher.Fetch(ctx, detailURL)
	if err != nil {
		return err
	}
	defer body.Close()

	detail, err := ParseSubjectDetailHTML(body)
	if err != nil {
		return err
	}
	if detail.Year > 0 {
		m.Year = detail.Year
	}
	if detail.Rating > 0 {
		m.Rating = detail.Rating
	}
	if detail.PosterURL != "" {
		m.PosterURL = detail.PosterURL
	}
	if detail.MediaType != "" {
		m.MediaType = detail.MediaType
	}
	if len(detail.Genres) > 0 {
		m.Tags = mergeTags(m.Tags, detail.Genres)
	}
	return nil
}

func (s *service) handleAwardCrawl(ctx context.Context, t *task.Task) (any, error) {
	var p AwardTaskPayload
	if err := json.Unmarshal(t.Payload, &p); err != nil {
		return nil, fmt.Errorf("invalid award payload: %w", err)
	}

	aw, err := s.awardRepo.EnsureByName(ctx, p.AwardName, "", p.TargetURL)
	if err != nil {
		return nil, err
	}
	if p.Edition != "" {
		_ = s.awardRepo.UpdateEditionStatus(ctx, aw.ID, p.Edition, string(task.StateRunning))
	}

	body, err := s.fetcher.Fetch(ctx, p.TargetURL)
	if err != nil {
		if p.Edition != "" {
			_ = s.awardRepo.UpdateEditionStatus(ctx, aw.ID, p.Edition, string(task.StateFailed))
		}
		return nil, err
	}
	page, err := ParseAwardPage(body)
	body.Close()
	if err != nil {
		return nil, err
	}
	if p.Year == 0 && page.Year > 0 {
		p.Year = page.Year
		t.Payload = task.MarshalJSONText(p)
	}
	if aw.Country == "" && page.Country != "" {
		_ = s.awardRepo.UpdateCountry(ctx, aw.ID, page.Country)
	}
	for _, ed := range page.Editions {
		_ = s.awardRepo.UpsertEdition(ctx, &award.AwardEdition{
			AwardID: aw.ID,
			Edition: ed.Edition,
			Year:    ed.Year,
			URL:     ed.URL,
		})
	}
	if p.Edition != "" && p.Year > 0 {
		_ = s.awardRepo.UpsertEdition(ctx, &award.AwardEdition{
			AwardID: aw.ID,
			Edition: p.Edition,
			Year:    p.Year,
			URL:     p.TargetURL,
		})
	}

	var res TaskResult
	items := page.Items
	for i := range items {
		m := &items[i]
		if p.Year > 0 && m.Year == 0 {
			m.Year = p.Year
		}
		m.Tags = ""

		var existing *movie.Movie
		var lookupErr error
		if m.ExternalID != "" {
			existing, lookupErr = s.movieRepo.GetByExternalID(ctx, m.ExternalID)
		}

		var savedMovie *movie.Movie
		if p.SkipExisting && m.ExternalID != "" && lookupErr == nil {
			savedMovie = existing
			res.Skipped++
		} else {
			if m.ExternalID != "" && lookupErr == nil && existing != nil {
				m.Tags = existing.Tags
			}
			if err := s.movieRepo.UpsertByExternalID(ctx, m); err != nil {
				slog.Warn("upsert movie failed", "task_id", t.ID, "title", m.Title, "error", err)
				continue
			}
			savedMovie = m
			res.Imported++
			if m.ExternalID != "" {
				_, _ = s.taskSvc.EnqueueChild(ctx, t.ID, TaskTypeMovie, MovieTaskPayload{
					MovieID:    savedMovie.ID,
					ExternalID: m.ExternalID,
					Title:      m.Title,
				})
			}
		}

		edition := p.Edition
		if edition == "" && p.Year > 0 {
			edition = fmt.Sprintf("%d", p.Year)
		}
		category := m.TempCategory
		if category == "" {
			category = "Award"
		}
		if err := s.awardRepo.UpsertNomination(ctx, &award.Nomination{
			AwardID:  aw.ID,
			MovieID:  savedMovie.ID,
			Edition:  edition,
			Year:     p.Year,
			Category: category,
			Status:   "winner",
		}); err != nil {
			slog.Warn("upsert nomination failed", "task_id", t.ID, "movie_id", savedMovie.ID, "error", err)
		}
	}

	if p.Edition != "" {
		_ = s.awardRepo.UpdateEditionStatus(ctx, aw.ID, p.Edition, string(task.StateDone))
	}
	slog.Info("award crawl completed", "task_id", t.ID, "imported", res.Imported, "skipped", res.Skipped)
	return res, nil
}

func (s *service) handleMovieCrawl(ctx context.Context, t *task.Task) (any, error) {
	var p MovieTaskPayload
	if err := json.Unmarshal(t.Payload, &p); err != nil {
		return nil, fmt.Errorf("invalid movie payload: %w", err)
	}
	if _, err := s.EnrichMovie(ctx, p.MovieID); err != nil {
		if strings.Contains(err.Error(), "429") {
			slog.Warn("rate limited (429), backing off worker", "task_id", t.ID, "cooldown", "15s")
			time.Sleep(15 * time.Second)
		}
		return nil, err
	}
	time.Sleep(1500 * time.Millisecond)
	return TaskResult{Imported: 1}, nil
}

func (s *service) handleEnrich(ctx context.Context, t *task.Task) (any, error) {
	paged, err := s.movieRepo.List(ctx, movie.ListFilter{Page: 1, PageSize: 100})
	if err != nil {
		return nil, err
	}
	movies := paged.Items
	var res TaskResult

	for i := range movies {
		m := &movies[i]
		if m.ExternalID == "" || (m.Year > 0 && m.Rating > 0) {
			res.Skipped++
			continue
		}

		if err := s.applySubjectDetail(ctx, m); err != nil {
			slog.Warn("enrich fetch failed", "task_id", t.ID, "external_id", m.ExternalID, "error", err)
			if strings.Contains(err.Error(), "429") {
				return res, fmt.Errorf("rate limited (429) by douban; set cookie in Settings or retry later")
			}
			continue
		}

		if err := s.movieRepo.UpsertByExternalID(ctx, m); err != nil {
			slog.Warn("enrich save failed", "task_id", t.ID, "external_id", m.ExternalID, "error", err)
			continue
		}
		res.Imported++

		select {
		case <-ctx.Done():
			return res, ctx.Err()
		case <-time.After(800 * time.Millisecond):
		}
	}

	slog.Info("enrich completed", "task_id", t.ID, "updated", res.Imported)
	return res, nil
}

func buildDoubanAwardURL(awardName, edition string) string {
	if preset, ok := config.AwardPresets[awardName]; ok {
		return preset.BuildURL(edition)
	}
	slug := strings.ToLower(strings.TrimSpace(awardName))
	slug = strings.ReplaceAll(slug, " ", "-")
	num := strings.TrimRight(strings.TrimSpace(edition), "stndrdthSTNDRDTH")
	if num == "" {
		return fmt.Sprintf("https://movie.douban.com/awards/%s/", slug)
	}
	return fmt.Sprintf("https://movie.douban.com/awards/%s/%s/", slug, num)
}

func mergeTags(existing string, extras []string) string {
	seen := make(map[string]struct{})
	var merged []string
	for _, part := range strings.Split(existing, ",") {
		if t := strings.TrimSpace(part); t != "" {
			if _, ok := seen[t]; !ok {
				seen[t] = struct{}{}
				merged = append(merged, t)
			}
		}
	}
	for _, t := range extras {
		if _, ok := seen[t]; !ok {
			seen[t] = struct{}{}
			merged = append(merged, t)
		}
	}
	return strings.Join(merged, ",")
}
