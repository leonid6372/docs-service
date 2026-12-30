package postgres

import (
	"encoding/json"
	"errors"
	"time"

	"github.com/google/uuid"

	"github.com/leonid6372/docs-service/internal/domains"
)

var (
	ErrLoginDuplicate = errors.New("login duplicate ")
	ErrNotFound       = errors.New("not found")
	ErrInvalidUserID  = errors.New("invalid user id")
	ErrInvalidFilter  = errors.New("invalid filter")
	ErrDidNotOwnLock  = errors.New("did not own the lock")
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

type Session struct {
	TokenDigest []byte    `db:"token_digest"`
	UserID      int       `db:"user_id"`
	ExpiresAt   time.Time `db:"expires_at"`
}

func (s *Session) ToDomain() *domains.Session {
	return &domains.Session{
		TokenDigest: s.TokenDigest,
		UserID:      s.UserID,
		ExpiresAt:   s.ExpiresAt,
	}
}

type Document struct {
	ID        uuid.UUID       `db:"id"`
	UserID    int             `db:"user_id"`
	Name      string          `db:"name"`
	IsPublic  bool            `db:"is_public"`
	IsFile    bool            `db:"is_file"`
	Size      int64           `db:"size"`
	Mime      string          `db:"mime"`
	Etag      string          `db:"etag"`
	JSONBody  json.RawMessage `db:"json_body"`
	Status    string          `db:"status"`
	CreatedAt time.Time       `db:"created_at"`
	UpdatedAt time.Time       `db:"updated_at"`
	Grant     []int           `db:"-"`
}

func (d *Document) ToDomain() *domains.Document {
	return &domains.Document{
		ID:        d.ID,
		UserID:    d.UserID,
		Name:      d.Name,
		IsPublic:  d.IsPublic,
		IsFile:    d.IsFile,
		Size:      d.Size,
		Mime:      d.Mime,
		Etag:      d.Etag,
		JSONBody:  d.JSONBody,
		Status:    d.Status,
		CreatedAt: d.CreatedAt,
		UpdatedAt: d.UpdatedAt,
		Grant:     d.Grant,
	}
}
