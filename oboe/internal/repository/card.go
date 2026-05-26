package repository

import (
	"context"
	"time"

	"github.com/watanabe9090/oboe/internal/domain"
)

func (r *cardRepository) Create(ctx context.Context, card *domain.Card) error {
	cardDB := CardDB{}
	cardDB.FromDomain(*card)
	if err := r.db.Create(&cardDB).Error; err != nil {
		return err
	}
	card.ID = cardDB.ID
	return nil
}

func (r *cardRepository) Get(ctx context.Context, id uint) (domain.Card, error) {
	var cardDB CardDB
	err := r.db.First(&cardDB, id).Error
	return cardDB.ToDomain(), err
}

func (r *cardRepository) GetAll(ctx context.Context) ([]domain.Card, error) {
	var cards []CardDB
	err := r.db.Find(&cards).Error
	cardsDomain := make([]domain.Card, len(cards))
	for i, cardDB := range cards {
		cardsDomain[i] = cardDB.ToDomain()
	}
	return cardsDomain, err
}

func (r *cardRepository) Update(ctx context.Context, card *domain.Card) error {
	cardDB := CardDB{}
	cardDB.FromDomain(*card)
	return r.db.Save(&cardDB).Error
}

func (r *cardRepository) Delete(ctx context.Context, id uint) error {
	return r.db.Delete(&CardDB{}, id).Error
}

func (r *cardRepository) UpdateSRS(ctx context.Context, card *domain.Card) error {
	return r.db.Model(&CardDB{}).Where("id = ?", card.ID).Updates(map[string]interface{}{
		"ease_factor":  card.EaseFactor,
		"interval":     card.Interval,
		"repetitions":  card.Repetitions,
		"lapses":       card.Lapses,
		"due_at":       card.DueAt,
	}).Error
}

func (r *cardRepository) GetDue(ctx context.Context, deckID uint) ([]domain.Card, error) {
	var cards []CardDB
	err := r.db.Where("deck_id = ? AND (due_at IS NULL OR due_at <= ?)", deckID, time.Now()).Find(&cards).Error
	result := make([]domain.Card, len(cards))
	for i, c := range cards {
		result[i] = c.ToDomain()
	}
	return result, err
}
