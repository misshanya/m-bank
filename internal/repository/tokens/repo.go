package tokens

import (
	"github.com/valkey-io/valkey-go"
)

const (
	AccessTokenKeyTemplate  = "token.access:%s"
	RefreshTokenKeyTemplate = "token.refresh:%s"
)

type tokenRepo struct {
	client valkey.Client
}

func NewTokenRepo(client valkey.Client) *tokenRepo {
	return &tokenRepo{client: client}
}
