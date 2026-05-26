package repository

import (
	"context"
	"time"

	"github.com/watanabe9090/oboe/internal/domain"
)

func (r *deckRepository) Create(ctx context.Context, deck *domain.Deck) error {
	deckDB := DeckDB{}
	deckDB.FromDomain(*deck)
	if err := r.db.Create(&deckDB).Error; err != nil {
		return err
	}
	deck.ID = deckDB.ID
	return nil
}

func (r *deckRepository) Get(ctx context.Context, id uint) (domain.Deck, error) {
	var deckDB DeckDB
	err := r.db.Preload("Cards").First(&deckDB, id).Error
	return deckDB.ToDomain(), err
}

func (r *deckRepository) GetAll(ctx context.Context) ([]domain.Deck, error) {
	var decks []DeckDB
	err := r.db.Preload("Cards").Find(&decks).Error
	decksDomain := make([]domain.Deck, len(decks))
	for i, deckDB := range decks {
		decksDomain[i] = deckDB.ToDomain()
	}
	return decksDomain, err
}

func (r *deckRepository) Update(ctx context.Context, deck *domain.Deck) error {
	deckDB := DeckDB{}
	deckDB.FromDomain(*deck)
	return r.db.Save(&deckDB).Error
}

func (r *deckRepository) Delete(ctx context.Context, id uint) error {
	return r.db.Delete(&DeckDB{}, id).Error
}

func (r *deckRepository) GetDue(ctx context.Context, deckID uint) ([]domain.Card, error) {
	var cards []CardDB
	err := r.db.Where("deck_id = ? AND (due_at IS NULL OR due_at <= ?)", deckID, time.Now()).Find(&cards).Error
	result := make([]domain.Card, len(cards))
	for i, c := range cards {
		result[i] = c.ToDomain()
	}
	return result, err
}
