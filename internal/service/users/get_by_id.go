package users

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/misshanya/m-bank/internal/errorz"
	"github.com/misshanya/m-bank/internal/models"
)

func (s *userService) GetByID(ctx context.Context, uid uuid.UUID) (*models.User, error) {
	user, err := s.userRepo.GetByID(ctx, uid)
	if err != nil {
		if errors.Is(err, errorz.UserNotFound) {
			s.l.Warn("user not found",
				"user_id", uid,
			)
		} else {
			s.l.Error("failed to get user by id",
				"user_id", uid,
				"error", err,
			)
		}
	}

	return user, err
}
