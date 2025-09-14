package transactions

import (
	"context"

	"github.com/google/uuid"
	"github.com/misshanya/m-bank/internal/db/ent"
	"github.com/misshanya/m-bank/internal/db/ent/transaction"
	"github.com/misshanya/m-bank/internal/errorz"
	"github.com/misshanya/m-bank/internal/models"
	"github.com/misshanya/m-bank/internal/repository/mappers"
)

func (r *transactionRepo) GetByID(ctx context.Context, id uuid.UUID) (*models.Transaction, error) {
	t, err := r.client.Transaction.
		Query().
		Where(transaction.ID(id)).
		WithFromUser().
		WithToUser().
		Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, errorz.TransactionNotFound
		}
		return nil, err
	}

	return mappers.EntTransactionToModel(t), nil
}
