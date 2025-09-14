package transactions

import (
	"errors"
	"net/http"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
	"github.com/misshanya/m-bank/internal/errorz"
	"github.com/misshanya/m-bank/internal/models"
	"github.com/misshanya/m-bank/internal/transport/http/dto"
)

func (h *transactionHandler) Transfer(c echo.Context) error {
	userID := c.Get("user_id").(uuid.UUID)

	var req dto.TransactionTransferRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, dto.HTTPStatus{
			Code:    http.StatusBadRequest,
			Message: err.Error(),
		})
	}

	if err := h.validator.Struct(req); err != nil {
		return c.JSON(http.StatusBadRequest, dto.HTTPStatus{
			Code:    http.StatusBadRequest,
			Message: err.Error(),
		})
	}

	transaction := models.Transaction{
		FromUser: &models.User{
			ID: userID,
		},
		ToUser: &models.User{
			ID: req.ToUser,
		},
		Amount: req.Amount,
	}

	result, err := h.service.Transfer(c.Request().Context(), transaction)
	switch {
	case errors.Is(err, errorz.UserNotFound):
		return c.JSON(http.StatusNotFound, dto.HTTPStatus{
			Code:    http.StatusNotFound,
			Message: errorz.UserNotFound.Error(),
		})
	case errors.Is(err, errorz.NotEnoughBalance):
		return c.JSON(http.StatusUnprocessableEntity, dto.HTTPStatus{
			Code:    http.StatusUnprocessableEntity,
			Message: errorz.NotEnoughBalance.Error(),
		})
	case err != nil:
		return c.JSON(http.StatusInternalServerError, dto.HTTPStatus{
			Code:    http.StatusInternalServerError,
			Message: errorz.InternalServerError.Error(),
		})
	}

	resp := &dto.TransactionTransferResponse{
		ID: result.TransactionID,
		FromUser: &dto.User{
			ID:       result.FromUser.ID,
			Username: result.FromUser.Username,
			FullName: result.FromUser.FullName,
			Balance:  result.FromUser.Balance,
		},
		ToUser: &dto.User{
			ID:       result.ToUser.ID,
			Username: result.ToUser.Username,
			FullName: result.ToUser.FullName,
			Balance:  result.ToUser.Balance,
		},
		Amount: result.Amount,
	}
	return c.JSON(http.StatusCreated, resp)
}
