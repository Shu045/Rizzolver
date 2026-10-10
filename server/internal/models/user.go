package models

import "time"

type User struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	GitHubID  int64     `gorm:"uniqueIndex;not null" json:"github_id"`
	Username  string    `gorm:"not null" json:"username"`
	Name      string    `json:"name"`
	Email     string    `json:"email"`
	AvatarURL string    `json:"avatar_url"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
