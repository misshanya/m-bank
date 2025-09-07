package auth

import (
	"errors"
	"net/http"

	"github.com/labstack/echo/v4"
	"github.com/misshanya/m-bank/internal/errorz"
)

func (m *middleware) RequireAuth(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c echo.Context) error {
		token, err := c.Cookie("access_token")
		if err != nil {
			if errors.Is(err, http.ErrNoCookie) {
				return echo.NewHTTPError(http.StatusUnauthorized, errorz.Unauthorized)
			}
			return echo.NewHTTPError(http.StatusInternalServerError, errorz.InternalServerError)
		}

		userID, err := m.tokenService.GetUserByAccess(c.Request().Context(), token.Value)
		if err != nil {
			if errors.Is(err, errorz.TokenNotFound) {
				return echo.NewHTTPError(http.StatusUnauthorized, errorz.Unauthorized)
			}
			return echo.NewHTTPError(http.StatusInternalServerError, errorz.InternalServerError)
		}

		c.Set("user_id", userID)

		return next(c)
	}
}
