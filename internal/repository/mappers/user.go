package mappers

import (
	"github.com/misshanya/m-bank/internal/db/ent"
	"github.com/misshanya/m-bank/internal/models"
)

func EntUserToModel(u *ent.User) *models.User {
	return &models.User{
		ID:             u.ID,
		Username:       u.Username,
		FullName:       u.FullName,
		HashedPassword: u.Password,
		Balance:        u.Balance,
	}
}
