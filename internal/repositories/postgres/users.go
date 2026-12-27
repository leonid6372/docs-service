package postgres

import (
	"context"
	"errors"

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

	_, err := r.psql.Exec(
		ctx,
		query,
		user.Login,
		user.PasswordHash,
	)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return errs.NewStack(ErrDuplicateLogin)
		}
		return errs.NewStack(err)
	}

	return nil
}

func (r *usersRepo) GetUserByLogin(ctx context.Context, login string) (*domains.User, error) {
	return nil, nil
}
