package domain

import (
	"time"
)

type Audit struct {
	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt time.Time
	CreatedBy string
	UpdatedBy string
}

type Deck struct {
	ID          uint   `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Cards       []Card `json:"cards,omitempty"`
	Audit
}

type Card struct {
	ID          uint       `json:"id"`
	DeckID      uint       `json:"deck_id"`
	Front       string     `json:"front"`
	Back        string     `json:"back"`
	EaseFactor  float64    `json:"ease_factor"`
	Interval    int        `json:"interval"`
	Repetitions int        `json:"repetitions"`
	Lapses      int        `json:"lapses"`
	DueAt       *time.Time `json:"due_at"`
	Audit
}

type Revision struct {
	ID        uint      `json:"id"`
	CardID    uint      `json:"card_id"`
	Rating    int       `json:"rating"`
	CreatedAt time.Time `json:"created_at"`
	CreatedBy string    `json:"created_by"`
}
