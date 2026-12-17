package crawler

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"

	"gem_movies/internal/domain/movie"
	"github.com/PuerkitoBio/goquery"
)

const defaultGoldenGlobeURL = "https://movie.douban.com/awards/golden-globes/81/"

var subjectIDRe = regexp.MustCompile(`/subject/(\d+)/`)

// Fetcher abstracts HTTP retrieval so tests can stub network calls.
type Fetcher interface {
	Fetch(ctx context.Context, url string) (io.ReadCloser, error)
}

type httpFetcher struct {
	client *http.Client
}

// NewHTTPFetcher creates a Fetcher with a sensible timeout.
func NewHTTPFetcher() Fetcher {
	return &httpFetcher{
		client: &http.Client{Timeout: 15 * time.Second},
	}
}

func (f *httpFetcher) Fetch(ctx context.Context, url string) (io.ReadCloser, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36")
	resp, err := f.client.Do(req)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		resp.Body.Close()
		return nil, fmt.Errorf("unexpected status %d", resp.StatusCode)
	}
	return resp.Body, nil
}

// ParseGoldenGlobeHTML extracts movie/series entries from a Douban-style award page.
func ParseGoldenGlobeHTML(r io.Reader) ([]movie.Movie, error) {
	doc, err := goquery.NewDocumentFromReader(r)
	if err != nil {
		return nil, fmt.Errorf("parse html: %w", err)
	}

	var results []movie.Movie
	doc.Find(".awards .award-item, .article .item").Each(func(_ int, s *goquery.Selection) {
		link := s.Find("a[href*='/subject/']").First()
		href, _ := link.Attr("href")
		title := strings.TrimSpace(link.Text())
		if title == "" {
			return
		}

		extID := ""
		if m := subjectIDRe.FindStringSubmatch(href); len(m) == 2 {
			extID = m[1]
		}

		rating, _ := strconv.ParseFloat(strings.TrimSpace(s.Find(".rating_num, .rating").First().Text()), 64)
		year, _ := strconv.Atoi(strings.TrimSpace(s.Find(".year").First().Text()))

		mediaType := "movie"
		categoryText := strings.ToLower(s.Closest(".awards").Find("h2").Text())
		if strings.Contains(categoryText, "剧集") || strings.Contains(categoryText, "series") || strings.Contains(categoryText, "tv") {
			mediaType = "series"
		}

		results = append(results, movie.Movie{
			ExternalID: extID,
			MediaType:  mediaType,
			Title:      title,
			Year:       year,
			Rating:     rating,
			Tags:       "金球奖",
		})
	})

	return results, nil
}
