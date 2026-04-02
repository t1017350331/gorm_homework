package model

import "time"

type User struct {
	ID         uint
	Name       string `gorm:"size:64"`
	Email      string `gorm:"size:128;uniqueIndex"`
	PostNumber int64
	Posts      []Post // Has Many: One user has many Comment
	CreatedAt  time.Time
	UpdatedAt  time.Time
}
