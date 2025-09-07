package users

import (
	"context"
	"errors"
	"fmt"

	"github.com/misshanya/m-bank/internal/errorz"
	"github.com/misshanya/m-bank/internal/models"
)

type RefreshTokensResult struct {
	AccessToken  *models.Token
	RefreshToken *models.Token
}

func (s *userService) RefreshTokens(ctx context.Context, oldRefresh *models.Token) (*RefreshTokensResult, error) {
	uid, err := s.tokenService.GetUserByRefresh(ctx, oldRefresh.Value)
	if err != nil {
		if errors.Is(err, errorz.TokenNotFound) {
			s.l.Warn("refresh token not found",
				"token", oldRefresh.Value,
			)
		} else {
			s.l.Error("failed to get user by refresh token",
				"token", oldRefresh.Value,
				"error", err,
			)
		}
		return nil, fmt.Errorf("failed to get user by refresh token: %w", err)
	}

	err = s.tokenService.InvalidateRefresh(ctx, oldRefresh.Value)
	if err != nil {
		if errors.Is(err, errorz.TokenNotFound) {
			s.l.Warn("refresh token not found",
				"token", oldRefresh.Value,
			)
		} else {
			s.l.Error("failed to invalidate refresh token",
				"token", oldRefresh.Value,
				"error", err,
			)
		}
		return nil, fmt.Errorf("failed to invalidate refresh token: %w", err)
	}

	newAccess, err := s.tokenService.GenerateAccess(ctx, uid)
	if err != nil {
		s.l.Error("failed to generate access token",
			"user_id", uid,
			"error", err,
		)
		return nil, fmt.Errorf("failed to generate access token: %w", err)
	}

	newRefresh, err := s.tokenService.GenerateRefresh(ctx, uid)
	if err != nil {
		s.l.Error("failed to generate refresh token",
			"user_id", uid,
			"error", err,
		)
		return nil, fmt.Errorf("failed to generate refresh token: %w", err)
	}

	return &RefreshTokensResult{
		AccessToken:  newAccess,
		RefreshToken: newRefresh,
	}, nil
}
