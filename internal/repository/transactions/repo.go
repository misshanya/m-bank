package transactions

import (
	"github.com/misshanya/m-bank/internal/db/ent"
)

type transactionRepo struct {
	client *ent.Client
}

func NewTransactionRepo(client *ent.Client) *transactionRepo {
	return &transactionRepo{client: client}
}
