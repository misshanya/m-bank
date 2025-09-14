package models

import "github.com/google/uuid"

type Transaction struct {
	ID       uuid.UUID
	FromUser *User
	ToUser   *User
	Amount   int64
}
