package repository

import (
	"time"

	"github.com/watanabe9090/oboe/internal/domain"
	"gorm.io/gorm"
)

type Audit struct {
	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt gorm.DeletedAt `gorm:"index"`
	CreatedBy string
	UpdatedBy string
}

type DeckDB struct {
	ID          uint     `gorm:"primaryKey;column:id"`
	Name        string   `gorm:"column:name"`
	Description string   `gorm:"column:description"`
	Cards       []CardDB `gorm:"foreignKey:DeckID"`
	Audit
}

func (DeckDB) TableName() string {
	return "decks"
}

func (d *DeckDB) FromDomain(deck domain.Deck) {
	d.ID = deck.ID
	d.Name = deck.Name
	d.Description = deck.Description
	d.Cards = make([]CardDB, len(deck.Cards))
	for i, card := range deck.Cards {
		d.Cards[i].FromDomain(card)
	}
	d.CreatedAt = deck.CreatedAt
	d.UpdatedAt = deck.UpdatedAt
	d.DeletedAt = gorm.DeletedAt{Time: deck.DeletedAt, Valid: !deck.DeletedAt.IsZero()}
	d.CreatedBy = deck.CreatedBy
	d.UpdatedBy = deck.UpdatedBy
}
func (d *DeckDB) ToDomain() domain.Deck {
	cards := make([]domain.Card, len(d.Cards))
	for i, cardDB := range d.Cards {
		cards[i] = cardDB.ToDomain()
	}
	return domain.Deck{
		ID:          d.ID,
		Name:        d.Name,
		Description: d.Description,
		Cards:       cards,
		Audit: domain.Audit{
			CreatedAt: d.CreatedAt,
			UpdatedAt: d.UpdatedAt,
			DeletedAt: d.DeletedAt.Time,
			CreatedBy: d.CreatedBy,
			UpdatedBy: d.UpdatedBy,
		},
	}
}

type CardDB struct {
	ID          uint       `gorm:"primaryKey;column:id"`
	DeckID      uint       `gorm:"column:deck_id;index"`
	Front       string     `gorm:"column:front"`
	Back        string     `gorm:"column:back"`
	EaseFactor  float64    `gorm:"column:ease_factor;default:2.5"`
	Interval    int        `gorm:"column:interval;default:0"`
	Repetitions int        `gorm:"column:repetitions;default:0"`
	Lapses      int        `gorm:"column:lapses;default:0"`
	DueAt       *time.Time `gorm:"column:due_at"`
	Audit
}

func (CardDB) TableName() string {
	return "cards"
}

func (c *CardDB) FromDomain(card domain.Card) {
	c.ID = card.ID
	c.DeckID = card.DeckID
	c.Front = card.Front
	c.Back = card.Back
	c.EaseFactor = card.EaseFactor
	c.Interval = card.Interval
	c.Repetitions = card.Repetitions
	c.Lapses = card.Lapses
	c.DueAt = card.DueAt
	c.CreatedAt = card.CreatedAt
	c.UpdatedAt = card.UpdatedAt
	c.DeletedAt = gorm.DeletedAt{Time: card.DeletedAt, Valid: !card.DeletedAt.IsZero()}
	c.CreatedBy = card.CreatedBy
	c.UpdatedBy = card.UpdatedBy
}

func (c *CardDB) ToDomain() domain.Card {
	return domain.Card{
		ID:          c.ID,
		DeckID:      c.DeckID,
		Front:       c.Front,
		Back:        c.Back,
		EaseFactor:  c.EaseFactor,
		Interval:    c.Interval,
		Repetitions: c.Repetitions,
		Lapses:      c.Lapses,
		DueAt:       c.DueAt,
		Audit: domain.Audit{
			CreatedAt: c.CreatedAt,
			UpdatedAt: c.UpdatedAt,
			DeletedAt: c.DeletedAt.Time,
			CreatedBy: c.CreatedBy,
			UpdatedBy: c.UpdatedBy,
		},
	}
}

type RevisionDB struct {
	ID        uint      `gorm:"primaryKey;column:id"`
	CardID    uint      `gorm:"column:card_id;index"`
	Rating    int       `gorm:"column:rating"`
	CreatedAt time.Time `gorm:"column:created_at"`
	CreatedBy string    `gorm:"column:created_by"`
}

func (RevisionDB) TableName() string {
	return "revisions"
}

func (r *RevisionDB) FromDomain(rev domain.Revision) {
	r.ID = rev.ID
	r.CardID = rev.CardID
	r.Rating = rev.Rating
	r.CreatedAt = rev.CreatedAt
	r.CreatedBy = rev.CreatedBy
}

func (r *RevisionDB) ToDomain() domain.Revision {
	return domain.Revision{
		ID:        r.ID,
		CardID:    r.CardID,
		Rating:    r.Rating,
		CreatedAt: r.CreatedAt,
		CreatedBy: r.CreatedBy,
	}
}
