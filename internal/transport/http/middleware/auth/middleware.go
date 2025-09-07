package auth

import (
	"context"

	"github.com/google/uuid"
)

type tokenService interface {
	GetUserByAccess(ctx context.Context, token string) (uuid.UUID, error)
}

type middleware struct {
	tokenService tokenService
}

func NewMiddleware(tokenService tokenService) *middleware {
	return &middleware{
		tokenService: tokenService,
	}
}
