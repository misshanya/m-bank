package users

import (
	"errors"
	"net/http"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
	"github.com/misshanya/m-bank/internal/errorz"
	"github.com/misshanya/m-bank/internal/transport/http/dto"
)

func (h *userHandler) GetMe(c echo.Context) error {
	userID := c.Get("user_id").(uuid.UUID)

	result, err := h.service.GetByID(c.Request().Context(), userID)
	switch {
	case errors.Is(err, errorz.UserNotFound):
		return c.JSON(http.StatusNotFound, dto.HTTPStatus{
			Code:    http.StatusNotFound,
			Message: err.Error(),
		})
	case err != nil:
		return c.JSON(http.StatusInternalServerError, dto.HTTPStatus{
			Code:    http.StatusInternalServerError,
			Message: errorz.InternalServerError.Error(),
		})
	}

	resp := &dto.UserGetMeResponse{
		ID:       result.ID,
		Username: result.Username,
		FullName: result.FullName,
		Balance:  result.Balance,
	}
	return c.JSON(http.StatusOK, resp)
}
