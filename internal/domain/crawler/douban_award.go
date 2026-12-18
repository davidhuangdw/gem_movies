package crawler

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"regexp"
	"strconv"
	"strings"
	"time"

	"gem_movies/internal/domain/movie"
	"gem_movies/internal/infra/httpx"
	"github.com/PuerkitoBio/goquery"
)

var (
	subjectIDRe    = regexp.MustCompile(`/subject/(\d+)/`)
	awardEditionRe = regexp.MustCompile(`/awards/[^/]+/([^/]+)/?`)
)

// DiscoveredEdition represents a past edition link found on an award page.
type DiscoveredEdition struct {
	Edition string
	Year    int
	URL     string
}

// AwardPageData holds all information parsed from a single Douban award page.
type AwardPageData struct {
	Year     int
	Country  string
	Editions []DiscoveredEdition
	Items    []movie.Movie
}

// Fetcher abstracts HTTP retrieval so tests can stub network calls.
type Fetcher interface {
	Fetch(ctx context.Context, url string) (io.ReadCloser, error)
}

type httpFetcher struct {
	client   *http.Client
	cookieFn func() string
}

// NewHTTPFetcher creates a Fetcher with a sensible timeout and optional dynamic cookie provider.
func NewHTTPFetcher(cookieFn ...func() string) Fetcher {
	var fn func() string
	if len(cookieFn) > 0 {
		fn = cookieFn[0]
	}
	return &httpFetcher{
		client:   &http.Client{Timeout: 15 * time.Second},
		cookieFn: fn,
	}
}

func (f *httpFetcher) Fetch(ctx context.Context, url string) (io.ReadCloser, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", httpx.DoubanUserAgent)
	req.Header.Set("Referer", httpx.DoubanReferer)
	var cookie string
	if f.cookieFn != nil {
		cookie = f.cookieFn()
	}
	if cookie == "" {
		cookie = os.Getenv("DOUBAN_COOKIE")
	}
	if cookie != "" {
		req.Header.Set("Cookie", cookie)
	}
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

// ParseAwardPage parses edition year, country, past editions, and entries in a single DOM pass.
func ParseAwardPage(r io.Reader) (AwardPageData, error) {
	doc, err := goquery.NewDocumentFromReader(r)
	if err != nil {
		return AwardPageData{}, fmt.Errorf("parse html: %w", err)
	}

	var data AwardPageData
	if m := yearRe.FindStringSubmatch(doc.Find("title").First().Text()); len(m) == 2 {
		data.Year, _ = strconv.Atoi(m[1])
	}
	data.Country = detectAwardCountry(doc)
	data.Editions = extractAwardEditions(doc)
	data.Items = extractAwardItems(doc)

	return data, nil
}

func extractAwardItems(doc *goquery.Document) []movie.Movie {
	var results []movie.Movie
	doc.Find(".film, ul.subject_list li, .awards .award-item, .article .item").Each(func(_ int, s *goquery.Selection) {
		link := s.Find("p.title a[href*='/subject/'], h4 a[href*='/subject/'], a[href*='/subject/']").Last()
		href, _ := link.Attr("href")
		title := strings.TrimSpace(link.AttrOr("title", ""))
		if title == "" {
			title = strings.TrimSpace(link.Text())
		}
		if title == "" {
			return
		}

		extID := ""
		if m := subjectIDRe.FindStringSubmatch(href); len(m) == 2 {
			extID = m[1]
		}

		rating, _ := strconv.ParseFloat(strings.TrimSpace(s.Find(".rating_num, .rating").First().Text()), 64)
		year, _ := strconv.Atoi(strings.TrimSpace(s.Find(".year").First().Text()))
		awardName := extractCategoryName(s)

		mediaType := "movie"
		lowerAward := strings.ToLower(awardName)
		if strings.Contains(lowerAward, "剧集") || strings.Contains(lowerAward, "限定剧") || strings.Contains(lowerAward, "电视") || strings.Contains(lowerAward, "series") || strings.Contains(lowerAward, "tv") {
			mediaType = "series"
		}

		results = append(results, movie.Movie{
			ExternalID:   extID,
			MediaType:    mediaType,
			Title:        title,
			PosterURL:    strings.TrimSpace(s.Find("a.cover img").First().AttrOr("src", "")),
			Year:         year,
			Rating:       rating,
			TempCategory: awardName,
		})
	})
	return results
}

func extractCategoryName(s *goquery.Selection) string {
	if v := strings.TrimSpace(s.Find("p.aw").AttrOr("title", "")); v != "" {
		return v
	}
	if v := strings.TrimSpace(s.Closest(".awards, .award").Find("h2, h3").First().Text()); v != "" {
		return v
	}
	if v := strings.TrimSpace(s.Closest("ul.subject_list").PrevAllFiltered("h2, h3, .hd, .title").First().Text()); v != "" {
		return v
	}
	return strings.TrimSpace(s.Closest("div").Find("h2, h3, .hd").First().Text())
}

func extractAwardEditions(doc *goquery.Document) []DiscoveredEdition {
	var editions []DiscoveredEdition
	doc.Find("a[href*='/awards/']").Each(func(_ int, s *goquery.Selection) {
		href, _ := s.Attr("href")
		m := awardEditionRe.FindStringSubmatch(href)
		if len(m) != 2 {
			return
		}
		ym := yearRe.FindStringSubmatch(s.Text())
		if len(ym) != 2 {
			return
		}
		y, _ := strconv.Atoi(ym[1])
		if y == 0 {
			return
		}
		u := strings.TrimSpace(href)
		if strings.HasPrefix(u, "/") {
			u = "https://movie.douban.com" + u
		}
		editions = append(editions, DiscoveredEdition{
			Edition: m[1],
			Year:    y,
			URL:     u,
		})
	})
	return editions
}

func detectAwardCountry(doc *goquery.Document) string {
	text := doc.Find("title").Text() + " " + doc.Find(".award-info, .info, h1").Text()
	rules := []struct {
		keyword string
		country string
	}{
		{"美国", "USA"}, {"奥斯卡", "USA"}, {"金球奖", "USA"}, {"艾美奖", "USA"},
		{"日本", "Japan"}, {"东京", "Japan"},
		{"韩国", "South Korea"}, {"青龙", "South Korea"}, {"百想", "South Korea"},
		{"法国", "France"}, {"戛纳", "France"},
		{"英国", "UK"},
		{"德国", "Germany"}, {"柏林", "Germany"},
		{"意大利", "Italy"}, {"威尼斯", "Italy"},
		{"上海", "China"}, {"香港", "China"}, {"台湾", "China"}, {"中国", "China"},
		{"亚洲", "Asia"},
	}
	for _, rule := range rules {
		if strings.Contains(text, rule.keyword) {
			return rule.country
		}
	}
	return ""
}
