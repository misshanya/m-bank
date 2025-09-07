package users

import (
	"context"

	"github.com/go-playground/validator/v10"
	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
	"github.com/misshanya/m-bank/internal/models"
	userservice "github.com/misshanya/m-bank/internal/service/users"
)

type userService interface {
	Register(ctx context.Context, user *models.User) (*userservice.RegisterResult, error)
	Login(ctx context.Context, user *models.User) (*userservice.LoginResult, error)
	RefreshTokens(ctx context.Context, oldRefresh *models.Token) (*userservice.RefreshTokensResult, error)
	GetByID(ctx context.Context, uid uuid.UUID) (*models.User, error)
}

type authMiddleware interface {
	RequireAuth(next echo.HandlerFunc) echo.HandlerFunc
}

type userHandler struct {
	service        userService
	authMiddleware authMiddleware
	validator      *validator.Validate
}

func NewUserHandler(
	service userService,
	authMiddleware authMiddleware,
) *userHandler {
	return &userHandler{
		service:        service,
		authMiddleware: authMiddleware,
		validator:      validator.New(),
	}
}

func (h *userHandler) Setup(router *echo.Group) {
	router.POST("/register", h.Register)
	router.POST("/login", h.Login)
	router.POST("/token/refresh", h.RefreshTokens)

	router.GET("", h.GetMe, h.authMiddleware.RequireAuth)
}
