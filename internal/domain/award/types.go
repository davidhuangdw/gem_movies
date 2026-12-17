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
