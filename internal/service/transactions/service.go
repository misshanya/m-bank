package transactions

import (
	"context"
	"log/slog"

	"github.com/google/uuid"
	"github.com/misshanya/m-bank/internal/models"
	"github.com/misshanya/m-bank/internal/uow"
)

type uowProvider interface {
	NewUOW(ctx context.Context) (uow.UOW, error)
}

type userRepo interface {
	GetByID(ctx context.Context, id uuid.UUID) (*models.User, error)
	Update(ctx context.Context, user *models.User) error
}

type transactionService struct {
	l           *slog.Logger
	userRepo    userRepo
	uowProvider uowProvider
}

func NewTransactionService(
	l *slog.Logger,
	userRepo userRepo,
	uowProvider uowProvider,
) *transactionService {
	return &transactionService{
		l:           l,
		userRepo:    userRepo,
		uowProvider: uowProvider,
	}
}
