package users

import (
	"github.com/misshanya/m-bank/internal/db/ent"
	"github.com/misshanya/m-bank/internal/models"
)

type userRepo struct {
	client *ent.Client
}

func NewUserRepo(client *ent.Client) *userRepo {
	return &userRepo{client: client}
}

func entUserToModel(u *ent.User) *models.User {
	return &models.User{
		ID:             u.ID,
		Username:       u.Username,
		FullName:       u.FullName,
		HashedPassword: u.Password,
		Balance:        u.Balance,
	}
}
