package movie

import "time"

// AwardSummary represents a movie's award and category record for API responses.
type AwardSummary struct {
	AwardName string `json:"award_name"`
	Edition   string `json:"edition"`
	Year      int    `json:"year"`
	Category  string `json:"category"`
}

// Movie represents a film or TV series entity with rating and tags.
type Movie struct {
	ID           uint           `gorm:"primaryKey" json:"id"`
	ExternalID   string         `gorm:"size:64;uniqueIndex" json:"external_id"`
	MediaType    string         `gorm:"size:16;index;default:'movie'" json:"media_type"`
	Title        string         `gorm:"size:256;not null" json:"title"`
	PosterURL    string         `gorm:"size:512" json:"poster_url"`
	Year         int            `gorm:"index" json:"year"`
	Rating       float64        `gorm:"index" json:"rating"`
	Tags         string         `gorm:"size:512" json:"tags"`
	Awards       []AwardSummary `gorm:"-" json:"awards"`
	TempCategory string         `gorm:"-" json:"-"`
	CreatedAt    time.Time      `json:"created_at"`
	UpdatedAt    time.Time      `json:"updated_at"`
}

// CreateMovieRequest is the payload for creating a movie or series.
type CreateMovieRequest struct {
	ExternalID string  `json:"external_id"`
	MediaType  string  `json:"media_type"`
	Title      string  `json:"title" binding:"required"`
	PosterURL  string  `json:"poster_url"`
	Year       int     `json:"year"`
	Rating     float64 `json:"rating"`
	Tags       string  `json:"tags"`
}

// ListFilter defines server-side filtering, sorting, and pagination options.
type ListFilter struct {
	MediaType string
	Year      int
	Award     string
	Tags      []string
	Search    string
	Sort      string
	Page      int
	PageSize  int
}

// PagedMovies is the paginated response for movie listings.
type PagedMovies struct {
	Items    []Movie `json:"items"`
	Total    int64   `json:"total"`
	Page     int     `json:"page"`
	PageSize int     `json:"page_size"`
}
