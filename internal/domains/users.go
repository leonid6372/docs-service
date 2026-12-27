package domains

import (
	"context"
	"time"
)

type User struct {
	ID           int       `json:"id"`
	Login        string    `json:"login"`
	PasswordHash string    `json:"passwordHash"`
	CreatedAt    time.Time `json:"createdAt"`
}

type UsersRepo interface {
	CreateUser(ctx context.Context, user *User) error
	GetUserByLogin(ctx context.Context, login string) (*User, error)
}
