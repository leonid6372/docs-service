package users

import "github.com/leonid6372/docs-service/internal/domains"

type Service struct {
	usersRepo domains.UsersRepo
}

func NewService(usersRepo domains.UsersRepo) *Service {
	return &Service{
		usersRepo: usersRepo,
	}
}
