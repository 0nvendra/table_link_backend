package entity

import (
	"time"
)

type Ingredient struct {
	UUID        string     `json:"uuid"`
	Name        string     `json:"name"`
	CauseAlergy bool       `json:"cause_alergy"`
	Type        int        `json:"type"`
	Status      int        `json:"status"`
	CreatedAt   *time.Time `json:"created_at"`
	UpdatedAt   *time.Time `json:"updated_at"`
	DeletedAt   *time.Time `json:"deleted_at,omitempty"`
}

// TypeLabel returns human-readable type
func (i *Ingredient) TypeLabel() string {
	switch i.Type {
	case 1:
		return "veggie"
	case 2:
		return "vegan"
	default:
		return "none"
	}
}

// IsActive returns true if status = 1
func (i *Ingredient) IsActive() bool {
	return i.Status == 1
}
