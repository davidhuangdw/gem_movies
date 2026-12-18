package crawler

import (
	"strings"
	"testing"
)

func TestParseGoldenGlobeHTML(t *testing.T) {
	sample := `
	<div class="awards">
		<h2>最佳剧情片</h2>
		<div class="award-item">
			<a href="https://movie.douban.com/subject/35613853/">奥本海默</a>
			<span class="year">2023</span>
			<span class="rating_num">8.8</span>
		</div>
	</div>
	<div class="awards">
		<h2>最佳剧情类剧集</h2>
		<div class="award-item">
			<a href="https://movie.douban.com/subject/35056342/">继承之战 第四季</a>
			<span class="year">2023</span>
			<span class="rating_num">9.2</span>
		</div>
	</div>`

	data, err := ParseAwardPage(strings.NewReader(sample))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	items := data.Items
	if len(items) != 2 {
		t.Fatalf("expected 2 items, got %d", len(items))
	}
	if items[0].ExternalID != "35613853" || items[0].MediaType != "movie" || items[0].Rating != 8.8 {
		t.Errorf("unexpected first item: %+v", items[0])
	}
	if items[1].ExternalID != "35056342" || items[1].MediaType != "series" || items[1].Rating != 9.2 {
		t.Errorf("unexpected second item: %+v", items[1])
	}
}
