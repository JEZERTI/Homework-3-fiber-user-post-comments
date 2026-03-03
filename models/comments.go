package models

import "time"

type Comments struct {
	ID        int       `json:"id"`
	User_id   int       `json:"user_id"`
	Post_id   int       `json:"post_id"`
	Content   string    `json:"content"`
	CreatedAt time.Time `json:"created_at"`
}
