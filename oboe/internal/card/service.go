package card

import (
	"context"

	"github.com/watanabe9090/oboe/internal/domain"
	"github.com/watanabe9090/oboe/internal/middleware"
)

type cardService struct {
	repo domain.CardRepository
}

func NewCardService(repo domain.CardRepository) domain.CardService {
	return &cardService{repo: repo}
}

func (s *cardService) GetAll(ctx context.Context) ([]domain.Card, error) {
	return s.repo.GetAll(ctx)
}

func (s *cardService) Create(ctx context.Context, card *domain.Card) error {
	username := middleware.UsernameFromCtx(ctx)
	card.CreatedBy = username
	card.UpdatedBy = username
	return s.repo.Create(ctx, card)
}

func (s *cardService) Get(ctx context.Context, id uint) (domain.Card, error) {
	return s.repo.Get(ctx, id)
}

func (s *cardService) Update(ctx context.Context, card *domain.Card) error {
	card.UpdatedBy = middleware.UsernameFromCtx(ctx)
	return s.repo.Update(ctx, card)
}

func (s *cardService) Delete(ctx context.Context, id uint) error {
	return s.repo.Delete(ctx, id)
}
