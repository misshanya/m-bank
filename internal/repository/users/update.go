package users

import (
	"context"

	"github.com/misshanya/m-bank/internal/db/ent"
	"github.com/misshanya/m-bank/internal/errorz"
	"github.com/misshanya/m-bank/internal/models"
)

func (r *userRepo) Update(ctx context.Context, user *models.User) error {
	_, err := r.client.User.
		UpdateOneID(user.ID).
		SetUsername(user.Username).
		SetFullName(user.FullName).
		SetPassword(user.HashedPassword).
		SetBalance(user.Balance).
		Save(ctx)

	if ent.IsNotFound(err) {
		return errorz.UserNotFound
	}
	if ent.IsConstraintError(err) {
		return errorz.UsernameAlreadyTaken
	}

	return err
}
