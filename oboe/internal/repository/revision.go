package repository

import (
	"context"

	"github.com/watanabe9090/oboe/internal/domain"
)

func (r *revisionRepository) Create(ctx context.Context, revision *domain.Revision) error {
	revDB := RevisionDB{}
	revDB.FromDomain(*revision)
	if err := r.db.Create(&revDB).Error; err != nil {
		return err
	}
	revision.ID = revDB.ID
	return nil
}
