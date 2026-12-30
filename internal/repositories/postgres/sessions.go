package postgres

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/leonid6372/docs-service/internal/domains"
	"github.com/leonid6372/docs-service/pkg/errs"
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
	query := `INSERT INTO sessions (token_digest, user_id, expires_at) VALUES ($1, $2, $3)`

	if _, err := r.psql.Exec(
		ctx,
		query,
		session.TokenDigest,
		session.UserID,
		session.ExpiresAt,
	); err != nil {
		return errs.NewStack(err)
	}

	return nil
}

func (r *sessionsRepo) GetSessionByDigest(ctx context.Context, digest []byte) (*domains.Session, error) {
	query := `SELECT token_digest, user_id, expires_at
		FROM sessions
		WHERE token_digest = $1`

	session := &Session{}
	err := r.psql.QueryRow(ctx, query, digest).Scan(&session.TokenDigest, &session.UserID, &session.ExpiresAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, errs.NewStack(err)
	}

	return session.ToDomain(), nil
}

func (r *sessionsRepo) DeleteSessionByDigest(ctx context.Context, digest []byte) error {
	query := `DELETE FROM sessions WHERE token_digest = $1`

	_, err := r.psql.Exec(ctx, query, digest)
	if err != nil {
		return errs.NewStack(err)
	}

	return nil
}
