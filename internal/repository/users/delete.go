package users

import (
	"context"

	"github.com/google/uuid"
	"github.com/misshanya/m-bank/internal/db/ent"
	"github.com/misshanya/m-bank/internal/errorz"
)

func (r *userRepo) Delete(ctx context.Context, id uuid.UUID) error {
	err := r.client.User.
		DeleteOneID(id).
		Exec(ctx)

	if ent.IsNotFound(err) {
		return errorz.UserNotFound
	}

	return err
}
