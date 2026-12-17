package movie

import "time"

// Movie represents a film or TV series entity with rating and tags.
type Movie struct {
	ID         uint      `gorm:"primaryKey" json:"id"`
	ExternalID string    `gorm:"size:64;uniqueIndex" json:"external_id"`
	MediaType  string    `gorm:"size:16;index;default:'movie'" json:"media_type"`
	Title      string    `gorm:"size:256;not null" json:"title"`
	Year       int       `gorm:"index" json:"year"`
	Rating     float64   `gorm:"index" json:"rating"`
	Tags       string    `gorm:"size:512" json:"tags"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

// CreateMovieRequest is the payload for creating a movie or series.
type CreateMovieRequest struct {
	ExternalID string  `json:"external_id"`
	MediaType  string  `json:"media_type"`
	Title      string  `json:"title" binding:"required"`
	Year       int     `json:"year"`
	Rating     float64 `json:"rating"`
	Tags       string  `json:"tags"`
}
