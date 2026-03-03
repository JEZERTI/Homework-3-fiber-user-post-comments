package models

import "time"

type Posts struct {
	ID        int       `json:"id"`
	User_id   int       `json:"user_id"`
	Content   string    `json:"content"`
	CreatedAt time.Time `json:"created_at"`
}
