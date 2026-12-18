package award

import "time"

// Award represents a film festival or award body (e.g., Oscars, Cannes).
type Award struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	Name      string    `gorm:"size:128;uniqueIndex;not null" json:"name"`
	Country   string    `gorm:"size:64" json:"country"`
	SourceURL string    `gorm:"size:512" json:"source_url"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// CreateAwardRequest is the payload for creating a new award.
type CreateAwardRequest struct {
	Name      string `json:"name" binding:"required"`
	Country   string `json:"country"`
	SourceURL string `json:"source_url"`
}

// Nomination links a movie to an award edition and category.
type Nomination struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	AwardID   uint      `gorm:"uniqueIndex:idx_nomination_unique;not null" json:"award_id"`
	MovieID   uint      `gorm:"uniqueIndex:idx_nomination_unique;not null" json:"movie_id"`
	Edition   string    `gorm:"size:32;uniqueIndex:idx_nomination_unique;not null" json:"edition"`
	Year      int       `gorm:"index" json:"year"`
	Category  string    `gorm:"size:128;uniqueIndex:idx_nomination_unique;not null" json:"category"`
	Status    string    `gorm:"size:16;default:'winner'" json:"status"`
	CreatedAt time.Time `json:"created_at"`
}

// AwardEdition stores the discovered edition-to-year mapping for an award.
type AwardEdition struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	AwardID   uint      `gorm:"uniqueIndex:idx_award_edition;not null" json:"award_id"`
	Edition   string    `gorm:"size:32;uniqueIndex:idx_award_edition;not null" json:"edition"`
	Year      int       `gorm:"index" json:"year"`
	URL       string    `gorm:"size:512" json:"url"`
	Status    string    `gorm:"size:16;default:'never'" json:"status"`
	CreatedAt time.Time `json:"created_at"`
}

// NominationDetail includes joined movie fields for UI display.
type NominationDetail struct {
	Nomination
	MovieTitle string  `json:"movie_title"`
	PosterURL  string  `json:"poster_url"`
	Rating     float64 `json:"rating"`
	MediaType  string  `json:"media_type"`
}
