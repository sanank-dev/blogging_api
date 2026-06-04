package model

import "time"

type Post struct {
	ID        int       `json:"id"`
	Title     string    `json:"title" binding:"required"`
	Content   string    `json:"content" binding:"required"`
	Category  string    `json:"category"`
	Tags      []string  `json:"tags"` // Maps to TEXT[]
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
