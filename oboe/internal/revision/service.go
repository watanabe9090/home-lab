package revision

import (
	"context"
	"fmt"
	"math"
	"time"

	"github.com/watanabe9090/oboe/internal/domain"
	"github.com/watanabe9090/oboe/internal/middleware"
)

type revisionService struct {
	cardRepo     domain.CardRepository
	revisionRepo domain.RevisionRepository
}

func NewRevisionService(cardRepo domain.CardRepository, revisionRepo domain.RevisionRepository) domain.RevisionService {
	return &revisionService{cardRepo: cardRepo, revisionRepo: revisionRepo}
}

func (s *revisionService) Create(ctx context.Context, cardID uint, rating int) (domain.Revision, error) {
	if rating < 1 || rating > 4 {
		return domain.Revision{}, fmt.Errorf("rating must be between 1 and 4")
	}

	card, err := s.cardRepo.Get(ctx, cardID)
	if err != nil {
		return domain.Revision{}, fmt.Errorf("card not found: %w", err)
	}

	if card.EaseFactor == 0 {
		card.EaseFactor = 2.5
	}

	applySchedule(&card, rating)

	if err := s.cardRepo.UpdateSRS(ctx, &card); err != nil {
		return domain.Revision{}, fmt.Errorf("failed to update card srs: %w", err)
	}

	username := middleware.UsernameFromCtx(ctx)
	rev := domain.Revision{
		CardID:    cardID,
		Rating:    rating,
		CreatedAt: time.Now(),
		CreatedBy: username,
	}
	if err := s.revisionRepo.Create(ctx, &rev); err != nil {
		return domain.Revision{}, fmt.Errorf("failed to save revision: %w", err)
	}

	return rev, nil
}

// applySchedule updates card SRS fields using a simplified SM-2 algorithm.
// Ratings: 1=Again, 2=Hard, 3=Good, 4=Easy
func applySchedule(card *domain.Card, rating int) {
	now := time.Now()

	switch rating {
	case 1: // Again
		card.Interval = 1
		card.EaseFactor = math.Max(1.3, card.EaseFactor-0.2)
		card.Lapses++
		card.Repetitions = 0
	case 2: // Hard
		card.Interval = max(1, int(math.Round(float64(card.Interval)*1.2)))
		card.EaseFactor = math.Max(1.3, card.EaseFactor-0.15)
		card.Repetitions++
	case 3: // Good
		switch card.Repetitions {
		case 0:
			card.Interval = 1
		case 1:
			card.Interval = 6
		default:
			card.Interval = int(math.Round(float64(card.Interval) * card.EaseFactor))
		}
		card.Repetitions++
	case 4: // Easy
		switch card.Repetitions {
		case 0:
			card.Interval = 4
		case 1:
			card.Interval = 10
		default:
			card.Interval = int(math.Round(float64(card.Interval) * card.EaseFactor * 1.3))
		}
		card.EaseFactor += 0.15
		card.Repetitions++
	}

	due := now.Add(time.Duration(card.Interval) * 24 * time.Hour)
	card.DueAt = &due
}

