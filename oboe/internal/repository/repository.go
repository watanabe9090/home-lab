package repository

import (
	"github.com/watanabe9090/oboe/internal/domain"
	"gorm.io/gorm"
)

type deckRepository struct {
	db *gorm.DB
}

type cardRepository struct {
	db *gorm.DB
}

type revisionRepository struct {
	db *gorm.DB
}

func NewDeckRepository(db *gorm.DB) domain.DeckRepository {
	return &deckRepository{db: db}
}

func NewCardRepository(db *gorm.DB) domain.CardRepository {
	return &cardRepository{db: db}
}

func NewRevisionRepository(db *gorm.DB) domain.RevisionRepository {
	return &revisionRepository{db: db}
}
