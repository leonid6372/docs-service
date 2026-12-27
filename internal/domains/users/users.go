package users

import (
	"context"

	"github.com/leonid6372/docs-service/internal/domains"
	"github.com/leonid6372/docs-service/pkg/errs"
	"golang.org/x/crypto/bcrypt"
)

type Service struct {
	usersRepo domains.UsersRepo
}

func NewService(usersRepo domains.UsersRepo) *Service {
	return &Service{
		usersRepo: usersRepo,
	}
}

func (s *Service) CreateNewUser(ctx context.Context, login, password string) error {
	pswdHash, err := bcrypt.GenerateFromPassword([]byte(password), 0)
	if err != nil {
		return errs.NewStack(err)
	}

	if err := s.usersRepo.CreateUser(ctx, &domains.User{Login: login, PasswordHash: string(pswdHash)}); err != nil {
		return errs.NewStack(err)
	}

	return nil
}
