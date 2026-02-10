package repo

import (
	"context"

	"github.com/iamonah/bank/internal/db/sqlc"
	"github.com/iamonah/bank/internal/models"
)

type transferRepo struct {
	db *sqlc.SQLStore
}

func NewTransferRepo(db *sqlc.SQLStore) *transferRepo {
	return &transferRepo{db: db}
}

func NewAccountResp(acc *sqlc.Account) *models.Account {
	if acc == nil {
		return nil
	}
	return &models.Account{
		ID:       acc.ID,
		Owner:    acc.Owner,
		Balance:  acc.Balance,
		Currency: acc.Currency,
	}
}
func NewTransfResp(trans *sqlc.Transfer) *models.Transfer {
	if trans == nil {
		return nil
	}
	return &models.Transfer{
		ID:            trans.ID,
		FromAccountID: trans.FromAccountID,
		ToAccountID:   trans.ToAccountID,
		Amount:        trans.Amount,
		CreatedAt:     trans.CreatedAt,
	}
}

func NewEntryResp(entry *sqlc.Entry) *models.Entry {
	if entry == nil {
		return nil
	}
	return &models.Entry{
		ID:        entry.ID,
		AccountID: entry.AccountID,
		Amount:    entry.Amount,
		CreatedAt: entry.CreatedAt,
	}
}

func NewTransferTxResponse(txResult *sqlc.TransferTxResult) *models.TransferTxResult {
	return &models.TransferTxResult{
		Transfer:    NewTransfResp(txResult.Transfer),
		FromAccount: NewAccountResp(txResult.FromAccount),
		ToAccount:   NewAccountResp(txResult.ToAccount),
		FromEntry:   NewEntryResp(txResult.FromEntry),
		ToEntry:     NewEntryResp(txResult.ToEntry),
	}
}

func (r *transferRepo) CreateTransferTX(ctx context.Context, arg models.CreateTransferInput) (*models.TransferTxResult, error) {
	result, err := r.db.TransferTx(ctx, sqlc.TransferTxParams{
		FromAccountID: arg.FromAccountID,
		ToAccountID:   arg.ToAccountID,
		Amount:        arg.Amount,
	})
	return NewTransferTxResponse(result), err
}

func (r *transferRepo) CreateTransfer(ctx context.Context, arg models.CreateTransferInput) (*models.Transfer, error) {
	result, err := r.db.CreateTransfer(ctx, sqlc.CreateTransferParams{
		FromAccountID: arg.FromAccountID,
		ToAccountID:   arg.ToAccountID,
		Amount:        arg.Amount,
	})
	return toEntityTransfer(result), err
}

func (r *transferRepo) GetTransfer(ctx context.Context, id int64) (*models.Transfer, error) {
	result, err := r.db.GetTransfer(ctx, id)
	return toEntityTransfer(result), err
}

func (r *transferRepo) ListTransfers(ctx context.Context, arg models.ListTransfersInput) ([]*models.Transfer, error) {
	results, err := r.db.ListTransfers(ctx, sqlc.ListTransfersParams{
		FromAccountID: arg.FromAccountID,
		ToAccountID:   arg.ToAccountID,
		Limit:         arg.Limit,
		Offset:        arg.Offset,
	})
	if err != nil {
		return nil, err
	}
	transfers := make([]*models.Transfer, 0, len(results))
	for _, t := range results {
		transfers = append(transfers, toEntityTransfer(t))
	}
	return transfers, nil
}

func toEntityTransfer(t *sqlc.Transfer) *models.Transfer {
	return &models.Transfer{
		ID:            t.ID,
		FromAccountID: t.FromAccountID,
		ToAccountID:   t.ToAccountID,
		Amount:        t.Amount,
		CreatedAt:     t.CreatedAt,
	}
}
