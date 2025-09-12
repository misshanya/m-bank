package transactions

import (
	"context"
	"fmt"

	"github.com/misshanya/m-bank/internal/errorz"
	"github.com/misshanya/m-bank/internal/models"
)

func (s *transactionService) Transfer(ctx context.Context, transaction models.Transaction) error {
	tx, err := s.uowProvider.NewUOW(ctx)
	if err != nil {
		s.l.Error("failed to create uow",
			"error", err,
			"transaction", transaction,
		)
		return fmt.Errorf("failed to create uow: %w", err)
	}
	defer func() {
		if err := tx.Rollback(); err != nil {
			s.l.Error("failed to rollback transaction",
				"error", err,
			)
		}
	}()

	fromUser, err := tx.UserRepo().GetByID(ctx, transaction.FromUser)
	if err != nil {
		s.l.Error("failed to fetch fromUser",
			"error", err,
			"transaction", transaction,
		)
		return fmt.Errorf("failed to fetch fromUser: %w", err)
	}

	if fromUser.Balance < transaction.Amount {
		s.l.Warn("not enough balance",
			"transaction", transaction,
		)
		return errorz.NotEnoughBalance
	}

	fromUser.Balance -= transaction.Amount
	err = tx.UserRepo().Update(ctx, fromUser)
	if err != nil {
		s.l.Error("failed to update user balance",
			"error", err,
			"transaction", transaction,
			"user", fromUser,
		)
		return err
	}

	toUser, err := tx.UserRepo().GetByID(ctx, transaction.ToUser)
	if err != nil {
		s.l.Error("failed to fetch toUser",
			"error", err,
			"transaction", transaction,
		)
		return fmt.Errorf("failed to fetch toUser: %w", err)
	}

	toUser.Balance += transaction.Amount
	err = tx.UserRepo().Update(ctx, toUser)
	if err != nil {
		s.l.Error("failed to update user balance",
			"error", err,
			"transaction", transaction,
			"user", toUser,
		)
		return fmt.Errorf("failed to update user balance: %w", err)
	}

	return tx.Commit()
}
