package users

import (
	"context"

	"github.com/misshanya/m-bank/internal/db/ent"
	"github.com/misshanya/m-bank/internal/errorz"
	"github.com/misshanya/m-bank/internal/models"
	"github.com/misshanya/m-bank/internal/repository/mappers"
)

func (r *userRepo) Create(ctx context.Context, user models.User) (*models.User, error) {
	created, err := r.client.User.
		Create().
		SetPassword(user.HashedPassword).
		SetUsername(user.Username).
		SetFullName(user.FullName).
		Save(ctx)
	if err != nil {
		if ent.IsConstraintError(err) {
			return nil, errorz.UserAlreadyExists
		}
		return nil, err
	}

	return mappers.EntUserToModel(created), nil
}
