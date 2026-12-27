package models

import (
	"time"

	"go.laravel.com/model"
)

// Visitor owns the invoices that one browser sees. Nobody signs in, so the session remembers who it is.
type Visitor struct {
	model.Model

	ID         int64     `json:"id"`
	LastSeenAt time.Time `json:"last_seen_at"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`

	Invoices []Invoice `json:"invoices,omitzero" model:"has_many"`
}
