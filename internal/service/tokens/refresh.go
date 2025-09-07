package tokens

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/misshanya/m-bank/internal/errorz"
	"github.com/misshanya/m-bank/internal/models"
	"github.com/misshanya/m-bank/pkg/crypto"
)

func (s *tokenService) GenerateRefresh(ctx context.Context, uid uuid.UUID) (*models.Token, error) {
	token, err := crypto.GenerateToken(s.params.Size)
	if err != nil {
		return nil, err
	}

	expAt := time.Now().Add(s.params.RefreshTTL)
	err = s.tokenRepo.SetRefresh(ctx, uid, token, expAt)
	if err != nil {
		return nil, err
	}

	return &models.Token{
		Value:     token,
		ExpiresAt: expAt,
	}, nil
}

func (s *tokenService) GetUserByRefresh(ctx context.Context, token string) (uuid.UUID, error) {
	uid, err := s.tokenRepo.GetUserByRefresh(ctx, token)
	if err != nil {
		if errors.Is(err, errorz.TokenNotFound) {
			s.l.Warn("token not found",
				"token", token,
			)
		}
		return uuid.Nil, err
	}

	return uid, nil
}

func (s *tokenService) InvalidateRefresh(ctx context.Context, token string) error {
	return s.tokenRepo.InvalidateRefresh(ctx, token)
}
