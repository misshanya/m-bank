package users

import (
	"context"
	"errors"

	"github.com/misshanya/m-bank/internal/errorz"
	"github.com/misshanya/m-bank/internal/models"
)

type LoginResult struct {
	AccessToken  models.Token
	RefreshToken models.Token
}

func (s *userService) Login(ctx context.Context, inputUser *models.User) (*LoginResult, error) {
	user, err := s.userRepo.GetByUsername(ctx, inputUser.Username)
	if err != nil {
		if errors.Is(err, errorz.UserNotFound) {
			s.l.Warn("user not found to log in",
				"username", inputUser.Username,
			)
			return nil, errorz.InvalidCredentials
		} else {
			s.l.Error("failed to get user from repo",
				"username", inputUser.Username,
				"error", err,
			)
		}
		return nil, err
	}

	ok, err := s.hasher.Compare(user.HashedPassword, inputUser.Password)
	if err != nil {
		s.l.Error("failed to compare password",
			"username", inputUser.Username,
			"error", err,
		)
		return nil, err
	}
	if !ok {
		return nil, errorz.InvalidCredentials
	}

	accessToken, err := s.tokenService.GenerateAccess(ctx, user.ID)
	if err != nil {
		s.l.Error("failed to generate access token",
			"user_id", user.ID,
			"error", err,
		)
		return nil, err
	}

	refreshToken, err := s.tokenService.GenerateRefresh(ctx, user.ID)
	if err != nil {
		s.l.Error("failed to generate refresh token",
			"user_id", user.ID,
			"error", err,
		)
		return nil, err
	}

	return &LoginResult{
		AccessToken:  *accessToken,
		RefreshToken: *refreshToken,
	}, nil
}
