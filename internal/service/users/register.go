package users

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/misshanya/m-bank/internal/models"
)

type RegisterResult struct {
	ID           uuid.UUID
	AccessToken  models.Token
	RefreshToken models.Token
}

func (s *userService) Register(ctx context.Context, user *models.User) (*RegisterResult, error) {
	hash, err := s.hasher.Hash(user.Password)
	if err != nil {
		s.l.Error("failed to hash password",
			"error", err,
			"username", user.Username,
		)
		return nil, fmt.Errorf("failed to hash password: %w", err)
	}
	user.HashedPassword = hash

	user, err = s.userRepo.Create(ctx, *user)
	if err != nil {
		s.l.Error("failed to create user",
			"error", err,
			"username", user.Username,
		)
		return nil, fmt.Errorf("failed to create user: %w", err)
	}

	accessToken, err := s.tokenService.GenerateAccess(ctx, user.ID)
	if err != nil {
		s.l.Error("failed to generate access token",
			"user_id", user.ID,
		)
		return nil, fmt.Errorf("failed to generate access token: %w", err)
	}

	refreshToken, err := s.tokenService.GenerateRefresh(ctx, user.ID)
	if err != nil {
		s.l.Error("failed to generate refresh token",
			"user_id", user.ID,
		)
		return nil, fmt.Errorf("failed to generate refresh token: %w", err)
	}

	return &RegisterResult{
		ID:           user.ID,
		AccessToken:  *accessToken,
		RefreshToken: *refreshToken,
	}, nil
}
