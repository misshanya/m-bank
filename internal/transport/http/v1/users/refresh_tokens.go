package users

import (
	"errors"
	"net/http"

	"github.com/labstack/echo/v4"
	"github.com/misshanya/m-bank/internal/errorz"
	"github.com/misshanya/m-bank/internal/models"
	"github.com/misshanya/m-bank/internal/transport/http/dto"
)

func (h *userHandler) RefreshTokens(c echo.Context) error {
	refreshTokenCookie, err := c.Cookie("refresh_token")
	if err != nil {
		if errors.Is(err, http.ErrNoCookie) {
			return c.JSON(http.StatusUnauthorized, dto.HTTPStatus{
				Code:    http.StatusUnauthorized,
				Message: errorz.Unauthorized.Error(),
			})
		}
		return c.JSON(http.StatusInternalServerError, dto.HTTPStatus{
			Code:    http.StatusInternalServerError,
			Message: errorz.InternalServerError.Error(),
		})
	}

	refreshToken := &models.Token{
		Value:     refreshTokenCookie.Value,
		ExpiresAt: refreshTokenCookie.Expires,
	}

	result, err := h.service.RefreshTokens(c.Request().Context(), refreshToken)
	switch {
	case errors.Is(err, errorz.TokenNotFound):
		return c.JSON(http.StatusUnauthorized, dto.HTTPStatus{
			Code:    http.StatusUnauthorized,
			Message: errorz.Unauthorized.Error(),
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

	return c.NoContent(http.StatusOK)
}
