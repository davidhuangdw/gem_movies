package setting

import "time"

const KeyDoubanCookie = "douban_cookie"

// Setting stores a key-value configuration entry in SQLite.
type Setting struct {
	Key       string    `gorm:"primaryKey;size:64" json:"key"`
	Value     string    `gorm:"type:text" json:"value"`
	UpdatedAt time.Time `json:"updated_at"`
}

// UpdateDoubanCookieRequest is the payload for saving or clearing the Douban cookie.
type UpdateDoubanCookieRequest struct {
	Cookie string `json:"cookie"`
}

// DoubanCookieStatus describes whether a cookie is configured without exposing the full secret.
type DoubanCookieStatus struct {
	Configured bool   `json:"configured"`
	Masked     string `json:"masked"`
}
