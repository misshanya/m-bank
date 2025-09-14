package mappers

import (
	"github.com/misshanya/m-bank/internal/db/ent"
	"github.com/misshanya/m-bank/internal/models"
)

func EntTransactionToModel(t *ent.Transaction) *models.Transaction {
	return &models.Transaction{
		ID:       t.ID,
		FromUser: EntUserToModel(t.Edges.FromUser),
		ToUser:   EntUserToModel(t.Edges.ToUser),
		Amount:   t.Amount,
	}
}
