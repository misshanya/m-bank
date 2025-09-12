package users

import (
	"errors"
	"net/http"

	"github.com/labstack/echo/v4"
	"github.com/misshanya/m-bank/internal/errorz"
	"github.com/misshanya/m-bank/internal/models"
	"github.com/misshanya/m-bank/internal/transport/http/dto"
)

func (h *userHandler) Register(c echo.Context) error {
	var req dto.UserRegisterRequest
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

	reqUser := &models.User{
		Username: req.Username,
		Password: req.Password,
	}

	if req.FullName != nil {
		reqUser.FullName = *req.FullName
	}

	result, err := h.service.Register(c.Request().Context(), reqUser)
	switch {
	case errors.Is(err, errorz.UserAlreadyExists):
		return c.JSON(http.StatusConflict, dto.HTTPStatus{
			Code:    http.StatusConflict,
			Message: err.Error(),
		})
	case err != nil:
		return c.JSON(http.StatusInternalServerError, dto.HTTPStatus{
			Code:    http.StatusInternalServerError,
			Message: errorz.InternalServerError.Error(),
		})
	}

	c.SetCookie(
		&http.Cookie{
			Name:     "access_token",
			Value:    result.AccessToken.Value,
			HttpOnly: true,
			Expires:  result.AccessToken.ExpiresAt,
			Path:     "/",
		},
	)
	c.SetCookie(
		&http.Cookie{
			Name:     "refresh_token",
			Value:    result.RefreshToken.Value,
			HttpOnly: true,
			Expires:  result.RefreshToken.ExpiresAt,
			Path:     "/",
		},
	)

	return c.NoContent(http.StatusCreated)
}
