package tokens

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/misshanya/m-bank/internal/errorz"
	"github.com/valkey-io/valkey-go"
)

func (r *tokenRepo) SetAccess(ctx context.Context, uid uuid.UUID, token string, exp time.Time) error {
	return r.client.Do(ctx,
		r.client.B().
			Set().
			Key(fmt.Sprintf(AccessTokenKeyTemplate, token)).
			Value(uid.String()).
			Ex(time.Until(exp)).
			Build(),
	).Error()
}

func (r *tokenRepo) GetUserByAccess(ctx context.Context, token string) (uuid.UUID, error) {
	uidStr, err := r.client.Do(ctx,
		r.client.B().
			Get().
			Key(fmt.Sprintf(AccessTokenKeyTemplate, token)).
			Build(),
	).ToString()
	if errors.Is(err, valkey.Nil) {
		return uuid.Nil, errorz.TokenNotFound
	} else if err != nil {
		return uuid.Nil, err
	}

	uid, err := uuid.Parse(uidStr)
	if err != nil {
		return uuid.Nil, err
	}

	return uid, nil
}
