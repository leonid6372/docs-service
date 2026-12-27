package postgres

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/leonid6372/docs-service/internal/domains"
)

type sessionsRepo struct {
	psql *pgxpool.Pool
}

func NewSessionsRepo(pool *pgxpool.Pool) domains.SessionsRepo {
	return &sessionsRepo{
		psql: pool,
	}
}

func (r *sessionsRepo) CreateSession(ctx context.Context, session *domains.Session) error {
	return nil
}

func (r *sessionsRepo) GetSessionByDigest(ctx context.Context, tokenDigest []byte) (*domains.Session, error) {
	return nil, nil
}

func (r *sessionsRepo) DeleteSessionByDigest(ctx context.Context, tokenDigest []byte) error {
	return nil
}
