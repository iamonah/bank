package repo

import (
	"context"

	"github.com/iamonah/bank/internal/db/sqlc"
	"github.com/iamonah/bank/internal/models"
)

type entryRepo struct {
	db sqlc.SQLStore
}

func toEntityEntry(e *sqlc.Entry) models.Entry {
	return models.Entry{
		ID:        e.ID,
		AccountID: e.AccountID,
		Amount:    e.Amount,
		CreatedAt: e.CreatedAt,
	}
}

func NewEntryRepo(db sqlc.SQLStore) *entryRepo {
	return &entryRepo{db: db}
}

func (r *entryRepo) CreateEntry(ctx context.Context, arg models.CreateEntryInput) (models.Entry, error) {
	result, err := r.db.CreateEntry(ctx, sqlc.CreateEntryParams{
		AccountID: arg.AccountID,
		Amount:    arg.Amount,
	})
	return toEntityEntry(result), err
}

func (r *entryRepo) GetEntry(ctx context.Context, id int64) (models.Entry, error) {
	result, err := r.db.GetEntry(ctx, id)
	return toEntityEntry(result), err
}

func (r *entryRepo) ListEntries(ctx context.Context, arg models.ListEntriesInput) ([]models.Entry, error) {
	results, err := r.db.ListEntries(ctx, sqlc.ListEntriesParams{
		AccountID: arg.AccountID,
		Limit:     arg.Limit,
		Offset:    arg.Offset,
	})
	if err != nil {
		return nil, err
	}
	entries := make([]models.Entry, 0, len(results))
	for _, e := range results {
		entries = append(entries, toEntityEntry(e))
	}
	return entries, nil
}
