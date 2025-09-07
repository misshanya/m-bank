package tokens

import (
	"context"
	"log/slog"
	"time"

	"github.com/google/uuid"
)

type Params struct {
	AccessTTL  time.Duration
	RefreshTTL time.Duration
	Size       int
}

type tokenRepo interface {
	SetAccess(ctx context.Context, uid uuid.UUID, token string, exp time.Time) error
	GetUserByAccess(ctx context.Context, token string) (uuid.UUID, error)

	SetRefresh(ctx context.Context, uid uuid.UUID, token string, exp time.Time) error
	GetUserByRefresh(ctx context.Context, token string) (uuid.UUID, error)
	InvalidateRefresh(ctx context.Context, token string) error
}

type tokenService struct {
	l         *slog.Logger
	tokenRepo tokenRepo
	params    Params
}

func NewTokenService(l *slog.Logger, tokenRepo tokenRepo, params Params) *tokenService {
	return &tokenService{
		l:         l,
		tokenRepo: tokenRepo,
		params:    params,
	}
}
