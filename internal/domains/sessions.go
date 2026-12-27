package domains

import (
	"context"
	"time"
)

type Session struct {
	TokenDigest []byte    `json:"tokenDigest"`
	UserID      int       `json:"userId"`
	ExpiresAt   time.Time `json:"expiresAt"`
}

type SessionsRepo interface {
	CreateSession(ctx context.Context, session *Session) error
	GetSessionByDigest(ctx context.Context, digest []byte) (*Session, error)
	DeleteSessionByDigest(ctx context.Context, digest []byte) error
}
