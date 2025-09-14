package transactions

import (
	"context"

	"github.com/misshanya/m-bank/internal/models"
)

func (r *transactionRepo) Create(ctx context.Context, transaction models.Transaction) (*models.Transaction, error) {
	created, err := r.client.Transaction.
		Create().
		SetFromUserID(transaction.FromUser.ID).
		SetToUserID(transaction.ToUser.ID).
		SetAmount(transaction.Amount).
		Save(ctx)
	if err != nil {
		return nil, err
	}

	res, err := r.GetByID(ctx, created.ID)
	if err != nil {
		return nil, err
	}

	return res, nil
}
