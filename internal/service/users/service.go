package users

import (
	"context"
	"log/slog"

	"github.com/google/uuid"
	"github.com/misshanya/m-bank/internal/models"
)

type userRepo interface {
	Create(ctx context.Context, user models.User) (*models.User, error)
	GetByID(ctx context.Context, id uuid.UUID) (*models.User, error)
	GetByUsername(ctx context.Context, username string) (*models.User, error)
	Update(ctx context.Context, user *models.User) error
	Delete(ctx context.Context, id uuid.UUID) error
}

type tokenService interface {
	GenerateAccess(ctx context.Context, uid uuid.UUID) (*models.Token, error)
	GetUserByAccess(ctx context.Context, token string) (uuid.UUID, error)

	GenerateRefresh(ctx context.Context, uid uuid.UUID) (*models.Token, error)
	GetUserByRefresh(ctx context.Context, token string) (uuid.UUID, error)
	InvalidateRefresh(ctx context.Context, token string) error
}

type hasher interface {
	Hash(password string) (string, error)
	Compare(hash, password string) (bool, error)
}

type userService struct {
	l            *slog.Logger
	userRepo     userRepo
	hasher       hasher
	tokenService tokenService
}

func NewUserService(
	l *slog.Logger,
	userRepo userRepo,
	hasher hasher,
	tokenService tokenService,
) *userService {
	return &userService{
		l:            l,
		userRepo:     userRepo,
		hasher:       hasher,
		tokenService: tokenService,
	}
}
