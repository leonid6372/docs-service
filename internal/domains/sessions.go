package domains

import (
	"context"
	"time"
)

type Session struct {
	TokenDigest []byte    `json:"tokenDigest"`
	UserID      int       `json:"userId"`
	CreatedAt   time.Time `json:"createdAt"`
	ExpiresAt   time.Time `json:"expiresAt"`
}

type SessionsRepo interface {
	CreateSession(ctx context.Context, session *Session) error
	GetSessionByDigest(ctx context.Context, tokenDigest []byte) (*Session, error)
	DeleteSessionByDigest(ctx context.Context, tokenDigest []byte) error
}
