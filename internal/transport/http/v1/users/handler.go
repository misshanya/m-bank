package users

import (
	"context"

	"github.com/go-playground/validator/v10"
	"github.com/labstack/echo/v4"
	"github.com/misshanya/m-bank/internal/models"
	userservice "github.com/misshanya/m-bank/internal/service/users"
)

type userService interface {
	Register(ctx context.Context, user *models.User) (*userservice.RegisterResult, error)
	Login(ctx context.Context, user *models.User) (*userservice.LoginResult, error)
}

type userHandler struct {
	service   userService
	validator *validator.Validate
}

func NewUserHandler(
	service userService,
) *userHandler {
	return &userHandler{
		service:   service,
		validator: validator.New(),
	}
}

func (h *userHandler) Setup(router *echo.Group) {
	router.POST("/register", h.Register)
	router.POST("/login", h.Login)
}
