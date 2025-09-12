package models

import "github.com/google/uuid"

type Transaction struct {
	FromUser uuid.UUID
	ToUser   uuid.UUID
	Amount   int64
}
