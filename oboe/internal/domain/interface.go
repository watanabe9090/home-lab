package domain

import "context"

type DeckService interface {
	Create(ctx context.Context, deck *Deck) error
	Get(ctx context.Context, id uint) (Deck, error)
	GetAll(ctx context.Context) ([]Deck, error)
	Update(ctx context.Context, deck *Deck) error
	Delete(ctx context.Context, id uint) error
	GetDue(ctx context.Context, deckID uint) ([]Card, error)
}

type DeckRepository interface {
	Create(ctx context.Context, deck *Deck) error
	Get(ctx context.Context, id uint) (Deck, error)
	GetAll(ctx context.Context) ([]Deck, error)
	Update(ctx context.Context, deck *Deck) error
	Delete(ctx context.Context, id uint) error
	GetDue(ctx context.Context, deckID uint) ([]Card, error)
}

type CardService interface {
	Create(ctx context.Context, card *Card) error
	Get(ctx context.Context, id uint) (Card, error)
	GetAll(ctx context.Context) ([]Card, error)
	Update(ctx context.Context, card *Card) error
	Delete(ctx context.Context, id uint) error
}

type CardRepository interface {
	Create(ctx context.Context, card *Card) error
	Get(ctx context.Context, id uint) (Card, error)
	GetAll(ctx context.Context) ([]Card, error)
	Update(ctx context.Context, card *Card) error
	Delete(ctx context.Context, id uint) error
	UpdateSRS(ctx context.Context, card *Card) error
}

type RevisionService interface {
	Create(ctx context.Context, cardID uint, rating int) (Revision, error)
}

type RevisionRepository interface {
	Create(ctx context.Context, revision *Revision) error
}
