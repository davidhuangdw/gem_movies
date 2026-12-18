package crawler

import (
	"strings"
	"testing"
)

func TestParseSubjectDetailHTML(t *testing.T) {
	sample := `
	<h1>
		<span property="v:itemreviewed">粗野派 The Brutalist</span>
		<span class="year">(2024)</span>
	</h1>
	<div id="info">
		<span property="v:genre">剧情</span> / <span property="v:genre">传记</span>
	</div>
	<strong class="ll rating_num" property="v:average">7.4</strong>`

	detail, err := ParseSubjectDetailHTML(strings.NewReader(sample))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if detail.Year != 2024 {
		t.Errorf("expected year 2024, got %d", detail.Year)
	}
	if detail.Rating != 7.4 {
		t.Errorf("expected rating 7.4, got %v", detail.Rating)
	}
	if len(detail.Genres) != 2 || detail.Genres[0] != "剧情" || detail.Genres[1] != "传记" {
		t.Errorf("unexpected genres: %+v", detail.Genres)
	}
}
