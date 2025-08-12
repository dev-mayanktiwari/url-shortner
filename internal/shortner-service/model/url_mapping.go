package model

import "time"

type URLMapping struct {
	ID          int64     `gorm:"primaryKey;autoIncrement"`
	ShortCode   string    `gorm:"uniqueIndex;size:16;not null"`
	OriginalURL string    `gorm:"type:text;not null"`
	OwnerID     int64     `gorm:"not null"`
	CreatedAt   time.Time `gorm:"autoCreateTime"`
	ExpiresAt   *time.Time
	Clicks      int64 `gorm:"default:0;not null"`
}
