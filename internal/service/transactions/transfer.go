package transactions

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/misshanya/m-bank/internal/errorz"
	"github.com/misshanya/m-bank/internal/models"
)

type TransferResult struct {
	TransactionID uuid.UUID
	FromUser      *models.User
	ToUser        *models.User
	Amount        int64
}

func (s *transactionService) Transfer(ctx context.Context, transaction models.Transaction) (*TransferResult, error) {
	tx, err := s.uowProvider.NewUOW(ctx)
	if err != nil {
		s.l.Error("failed to create uow",
			"error", err,
			"transaction", transaction,
		)
		return nil, fmt.Errorf("failed to create uow: %w", err)
	}
	defer func() {
		if err := tx.Rollback(); err != nil {
			s.l.Error("failed to rollback transaction",
				"error", err,
			)
		}
	}()

	transaction.FromUser, err = tx.UserRepo().GetByID(ctx, transaction.FromUser.ID)
	if err != nil {
		s.l.Error("failed to fetch fromUser",
			"error", err,
			"transaction", transaction,
		)
		return nil, fmt.Errorf("failed to fetch fromUser: %w", err)
	}

	if transaction.FromUser.Balance < transaction.Amount {
		s.l.Warn("not enough balance",
			"transaction", transaction,
		)
		return nil, errorz.NotEnoughBalance
	}

	transaction.FromUser.Balance -= transaction.Amount
	err = tx.UserRepo().Update(ctx, transaction.FromUser)
	if err != nil {
		s.l.Error("failed to update user balance",
			"error", err,
			"transaction", transaction,
		)
		return nil, err
	}

	transaction.ToUser, err = tx.UserRepo().GetByID(ctx, transaction.ToUser.ID)
	if err != nil {
		s.l.Error("failed to fetch toUser",
			"error", err,
			"transaction", transaction,
		)
		return nil, fmt.Errorf("failed to fetch toUser: %w", err)
	}

	transaction.ToUser.Balance += transaction.Amount
	err = tx.UserRepo().Update(ctx, transaction.ToUser)
	if err != nil {
		s.l.Error("failed to update user balance",
			"error", err,
			"transaction", transaction,
		)
		return nil, fmt.Errorf("failed to update user balance: %w", err)
	}

	newTransaction, err := tx.TransactionRepo().Create(ctx, transaction)
	if err != nil {
		s.l.Error("failed to create transaction",
			"error", err,
			"transaction", transaction,
		)
		return nil, fmt.Errorf("failed to create transaction: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return nil, err
	}

	return &TransferResult{
		TransactionID: newTransaction.ID,
		FromUser:      transaction.FromUser,
		ToUser:        transaction.ToUser,
		Amount:        transaction.Amount,
	}, nil
}
