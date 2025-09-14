package uow

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/misshanya/m-bank/internal/db/ent"
	"github.com/misshanya/m-bank/internal/models"
	transactionrepo "github.com/misshanya/m-bank/internal/repository/transactions"
	userrepo "github.com/misshanya/m-bank/internal/repository/users"
)

type userRepo interface {
	Create(ctx context.Context, user models.User) (*models.User, error)
	GetByID(ctx context.Context, id uuid.UUID) (*models.User, error)
	GetByUsername(ctx context.Context, username string) (*models.User, error)
	Update(ctx context.Context, user *models.User) error
	Delete(ctx context.Context, id uuid.UUID) error
}

type transactionRepo interface {
	Create(ctx context.Context, transaction models.Transaction) (*models.Transaction, error)
	GetByID(ctx context.Context, id uuid.UUID) (*models.Transaction, error)
}

type UOW interface {
	UserRepo() userRepo
	TransactionRepo() transactionRepo
	Commit() error
	Rollback() error
}

type entUnitOfWork struct {
	tx *ent.Tx

	userRepo        userRepo
	transactionRepo transactionRepo
}

type entUnitOfWorkProvider struct {
	client *ent.Client
}

func NewEntUnitOfWorkProvider(client *ent.Client) *entUnitOfWorkProvider {
	return &entUnitOfWorkProvider{
		client: client,
	}
}

func (p *entUnitOfWorkProvider) NewUOW(ctx context.Context) (UOW, error) {
	tx, err := p.client.Tx(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to begin tx: %w", err)
	}

	return &entUnitOfWork{
		tx: tx,
	}, nil
}

func (u *entUnitOfWork) UserRepo() userRepo {
	if u.userRepo == nil {
		u.userRepo = userrepo.NewUserRepo(u.tx.Client())
	}
	return u.userRepo
}

func (u *entUnitOfWork) TransactionRepo() transactionRepo {
	if u.transactionRepo == nil {
		u.transactionRepo = transactionrepo.NewTransactionRepo(u.tx.Client())
	}
	return u.transactionRepo
}

func (u *entUnitOfWork) Commit() error {
	return u.tx.Commit()
}

func (u *entUnitOfWork) Rollback() error {
	return u.tx.Rollback()
}
