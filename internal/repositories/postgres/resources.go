package postgres

import (
	"errors"
	"time"

	"github.com/leonid6372/docs-service/internal/domains"
)

var (
	ErrDuplicateLogin = errors.New("duplicate login")
)

type User struct {
	ID           int       `db:"id"`
	Login        string    `db:"login"`
	PasswordHash string    `db:"password_hash"`
	CreatedAt    time.Time `db:"created_at"`
}

func (u *User) ToDomain() *domains.User {
	return &domains.User{
		ID:           u.ID,
		Login:        u.Login,
		PasswordHash: u.PasswordHash,
		CreatedAt:    u.CreatedAt,
	}
}
