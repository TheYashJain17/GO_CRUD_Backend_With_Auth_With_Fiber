package models

import "time"

type Item struct {
	ID          string    `db:"id" json:"id"`
	OwnerId     string    `db:"owner_id" json:"owner_id"`
	Title       string    `db:"title" json:"title"`
	Description string    `db:"description" json:"description"`
	CreatedAt   time.Time `db:"created_at" json:"created_at"`
}
