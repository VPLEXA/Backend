package entity

import "time"

// Like -.
type Like struct {
	ID        string    `json:"id"         example:"1"`
	UserID    string    `json:"user_id"    example:"2"`
	PostId    int64     `json:"post_id"       example:"3"`
	CreatedAt time.Time `json:"created_at"  example:"2026-01-01T00:00:00Z"`
} // @name entity.Like
