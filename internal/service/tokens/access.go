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

func (s *tokenService) GenerateAccess(ctx context.Context, uid uuid.UUID) (*models.Token, error) {
	token, err := crypto.GenerateToken(s.params.Size)
	if err != nil {
		return nil, err
	}

	expAt := time.Now().Add(s.params.AccessTTL)
	err = s.tokenRepo.SetAccess(ctx, uid, token, expAt)
	if err != nil {
		return nil, err
	}

	return &models.Token{
		Value:     token,
		ExpiresAt: expAt,
	}, nil
}

func (s *tokenService) GetUserByAccess(ctx context.Context, token string) (uuid.UUID, error) {
	uid, err := s.tokenRepo.GetUserByAccess(ctx, token)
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
