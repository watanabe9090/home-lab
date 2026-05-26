package deck

import (
	"context"

	"github.com/watanabe9090/oboe/internal/domain"
	"github.com/watanabe9090/oboe/internal/middleware"
)

type deckService struct {
	repo domain.DeckRepository
}

func NewDeckService(repo domain.DeckRepository) domain.DeckService {
	return &deckService{repo: repo}
}

func (s *deckService) GetAll(ctx context.Context) ([]domain.Deck, error) {
	return s.repo.GetAll(ctx)
}

func (s *deckService) Create(ctx context.Context, deck *domain.Deck) error {
	username := middleware.UsernameFromCtx(ctx)
	deck.CreatedBy = username
	deck.UpdatedBy = username
	return s.repo.Create(ctx, deck)
}

func (s *deckService) Get(ctx context.Context, id uint) (domain.Deck, error) {
	return s.repo.Get(ctx, id)
}

func (s *deckService) Update(ctx context.Context, deck *domain.Deck) error {
	deck.UpdatedBy = middleware.UsernameFromCtx(ctx)
	return s.repo.Update(ctx, deck)
}

func (s *deckService) Delete(ctx context.Context, id uint) error {
	return s.repo.Delete(ctx, id)
}

func (s *deckService) GetDue(ctx context.Context, deckID uint) ([]domain.Card, error) {
	return s.repo.GetDue(ctx, deckID)
}
