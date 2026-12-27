package postgres

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/leonid6372/docs-service/internal/domains"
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
	return nil
}

func (r *usersRepo) GetUserByLogin(ctx context.Context, login string) (*domains.User, error) {
	return nil, nil
}
