package crawler

const (
	TaskTypeAward  = "award"
	TaskTypeMovie  = "movie"
	TaskTypeEnrich = "enrich"
)

// AwardTaskPayload holds parameters for an award crawl task.
type AwardTaskPayload struct {
	AwardName    string `json:"award_name"`
	Edition      string `json:"edition,omitempty"`
	Year         int    `json:"year,omitempty"`
	TargetURL    string `json:"target_url"`
	SkipExisting bool   `json:"skip_existing"`
}

// MovieTaskPayload holds parameters for a single-movie detail crawl task.
type MovieTaskPayload struct {
	MovieID    uint   `json:"movie_id"`
	ExternalID string `json:"external_id"`
	Title      string `json:"title,omitempty"`
}

// TaskResult summarizes crawler task execution counts.
type TaskResult struct {
	Imported int `json:"imported"`
	Skipped  int `json:"skipped"`
}

// CrawlAwardRequest configures a generic award/edition crawl task.
type CrawlAwardRequest struct {
	AwardName    string `json:"award_name" binding:"required"`
	Edition      string `json:"edition"`
	Year         int    `json:"year"`
	URL          string `json:"url"`
	SkipExisting *bool  `json:"skip_existing"`
}
