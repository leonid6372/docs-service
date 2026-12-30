package postgres

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/leonid6372/docs-service/internal/domains"
	"github.com/leonid6372/docs-service/pkg/errs"
)

type usersRepo struct {
	psql *pgxpool.Pool
}

func NewUsersRepo(pool *pgxpool.Pool) domains.UsersRepo {
	return &usersRepo{
		psql: pool,
	}
}

func (r *usersRepo) CreateUser(ctx context.Context, user *domains.User) error {
	query := `INSERT INTO users (login, password_hash) VALUES ($1, $2)`

	_, err := r.psql.Exec(ctx, query, user.Login, user.PasswordHash)
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return errs.NewStack(ErrLoginDuplicate)
	}
	if err != nil {
		return errs.NewStack(err)
	}

	return nil
}

func (r *usersRepo) GetUserByLogin(ctx context.Context, login string) (*domains.User, error) {
	query := `SELECT id, login, password_hash, created_at
		FROM users
		WHERE login = $1`

	user := &User{}
	err := r.psql.QueryRow(ctx, query, login).Scan(&user.ID, &user.Login, &user.PasswordHash, &user.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, errs.NewStack(err)
	}

	return user.ToDomain(), nil
}
