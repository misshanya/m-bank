package models

import "github.com/google/uuid"

type User struct {
	ID             uuid.UUID
	Username       string
	FullName       string
	Password       string
	HashedPassword string
	Balance        int64
}
