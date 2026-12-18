package crawler

import (
	"fmt"
	"io"
	"regexp"
	"strconv"
	"strings"

	"github.com/PuerkitoBio/goquery"
)

var yearRe = regexp.MustCompile(`\((\d{4})\)`)

// SubjectDetail holds enriched fields parsed from a Douban subject page.
type SubjectDetail struct {
	Year      int
	Rating    float64
	PosterURL string
	MediaType string
	Genres    []string
}

// ParseSubjectDetailHTML extracts year, rating, and genres from a Douban subject page.
func ParseSubjectDetailHTML(r io.Reader) (SubjectDetail, error) {
	doc, err := goquery.NewDocumentFromReader(r)
	if err != nil {
		return SubjectDetail{}, fmt.Errorf("parse subject html: %w", err)
	}

	var detail SubjectDetail

	if m := yearRe.FindStringSubmatch(doc.Find("h1 .year").First().Text()); len(m) == 2 {
		detail.Year, _ = strconv.Atoi(m[1])
	}

	ratingText := strings.TrimSpace(doc.Find("strong.rating_num").First().Text())
	detail.Rating, _ = strconv.ParseFloat(ratingText, 64)

	detail.PosterURL = strings.TrimSpace(doc.Find("#mainpic img").First().AttrOr("src", ""))

	infoText := doc.Find("#info").Text()
	if strings.Contains(infoText, "集数:") || strings.Contains(infoText, "单集片长:") {
		detail.MediaType = "series"
	}

	doc.Find("#info span[property='v:genre']").Each(func(_ int, s *goquery.Selection) {
		if g := strings.TrimSpace(s.Text()); g != "" {
			detail.Genres = append(detail.Genres, g)
		}
	})

	return detail, nil
}
