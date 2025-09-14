package users

import (
	"context"

	"github.com/google/uuid"
	"github.com/misshanya/m-bank/internal/db/ent"
	"github.com/misshanya/m-bank/internal/db/ent/user"
	"github.com/misshanya/m-bank/internal/errorz"
	"github.com/misshanya/m-bank/internal/models"
	"github.com/misshanya/m-bank/internal/repository/mappers"
)

func (r *userRepo) GetByID(ctx context.Context, id uuid.UUID) (*models.User, error) {
	u, err := r.client.User.
		Query().
		Where(user.ID(id)).
		Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, errorz.UserNotFound
		}
		return nil, err
	}

	return mappers.EntUserToModel(u), nil
}
