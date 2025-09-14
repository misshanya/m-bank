package dto

import "github.com/google/uuid"

type Transaction struct {
	ID       uuid.UUID `json:"id" validate:"required,uuid"`
	FromUser *User     `json:"from_user" validate:"required,uuid"`
	ToUser   *User     `json:"to_user" validate:"required,uuid"`
	Amount   int64     `json:"amount" validate:"required,gt=0"`
}

type TransactionTransferRequest struct {
	ToUser uuid.UUID `json:"to_user" validate:"required,uuid"`
	Amount int64     `json:"amount" validate:"required,gt=0"`
}

type TransactionTransferResponse Transaction
