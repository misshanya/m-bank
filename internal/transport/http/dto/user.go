package dto

import "github.com/google/uuid"

type User struct {
	ID       uuid.UUID `json:"id"`
	Username string    `json:"username"`
	FullName string    `json:"full_name,omitempty"`
	Balance  int64     `json:"balance"`
}

type UserRegisterRequest struct {
	Username string  `json:"username" validate:"required,min=3,max=64"`
	FullName *string `json:"full_name,omitempty" validate:"omitempty,min=3,max=64"`
	Password string  `json:"password" validate:"required,min=8,max=128"`
}

type UserLoginRequest struct {
	Username string `json:"username" validate:"required,min=3,max=64"`
	Password string `json:"password" validate:"required,min=8,max=128"`
}

type UserGetMeResponse User
