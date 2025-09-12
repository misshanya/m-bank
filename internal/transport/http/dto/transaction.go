package dto

import "github.com/google/uuid"

type Transaction struct {
	FromUser uuid.UUID `json:"from_user" validate:"required,uuid"`
	ToUser   uuid.UUID `json:"to_user" validate:"required,uuid"`
	Amount   int64     `json:"amount" validate:"required,gt=0"`
}

type TransactionTransferRequest struct {
	ToUser uuid.UUID `json:"to_user" validate:"required,uuid"`
	Amount int64     `json:"amount" validate:"required,gt=0"`
}
