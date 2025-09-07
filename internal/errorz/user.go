package errorz

import "errors"

var (
	UserAlreadyExists    = errors.New("user already exists")
	UserNotFound         = errors.New("user not found")
	UsernameAlreadyTaken = errors.New("username already taken")
	InvalidCredentials   = errors.New("invalid credentials")
)
