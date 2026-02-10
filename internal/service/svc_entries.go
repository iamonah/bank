package service

import (
	"context"

	"github.com/iamonah/bank/internal/models"
	"github.com/iamonah/bank/internal/transport/sdk/errorutil"
)

type EntryRepository interface {
	CreateEntry(ctx context.Context, arg models.CreateEntryInput) (models.Entry, error)
	GetEntry(ctx context.Context, id int64) (models.Entry, error)
	ListEntries(ctx context.Context, arg models.ListEntriesInput) ([]models.Entry, error)
}

type EntryService struct {
	entryRepo EntryRepository
}

func NewEntryService(repo EntryRepository) *EntryService {
	return &EntryService{entryRepo: repo}
}
func (e *EntryService) CreateEntry(ctx context.Context, arg models.CreateEntryInput) (models.Entry, error) {
	_, err := e.entryRepo.CreateEntry(ctx, arg)
	if err != nil {
		return models.Entry{}, errorutil.NewAppError(errorutil.ErrInternal, "internal error", err)
	}
	return models.Entry{}, nil
}
