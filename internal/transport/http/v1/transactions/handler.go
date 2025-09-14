package transactions

import (
	"context"

	"github.com/go-playground/validator/v10"
	"github.com/labstack/echo/v4"
	"github.com/misshanya/m-bank/internal/models"
	transactionservice "github.com/misshanya/m-bank/internal/service/transactions"
)

type transactionService interface {
	Transfer(ctx context.Context, transaction models.Transaction) (*transactionservice.TransferResult, error)
}

type authMiddleware interface {
	RequireAuth(next echo.HandlerFunc) echo.HandlerFunc
}

type transactionHandler struct {
	service        transactionService
	authMiddleware authMiddleware
	validator      *validator.Validate
}

func NewTransactionHandler(
	service transactionService,
	authMiddleware authMiddleware,
) *transactionHandler {
	return &transactionHandler{
		service:        service,
		authMiddleware: authMiddleware,
		validator:      validator.New(),
	}
}

func (h *transactionHandler) Setup(router *echo.Group) {
	router.POST("", h.Transfer, h.authMiddleware.RequireAuth)
}
