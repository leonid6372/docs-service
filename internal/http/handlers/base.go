package handlers

import (
	"github.com/leonid6372/docs-service/internal/domains/documents"
	"github.com/leonid6372/docs-service/internal/domains/sessions"
	"github.com/leonid6372/docs-service/internal/domains/users"
)

//go:generate swag init --parseDependency --parseInternal --parseGoList -g ../../../cmd/app/main.go -o ../swagger

type Handlers struct {
	usersService     *users.Service
	sessionsService  *sessions.Service
	documentsService *documents.Service
}

func NewHandlers(usersService *users.Service, sessionsService *sessions.Service, documentsService *documents.Service) *Handlers {
	return &Handlers{
		usersService:     usersService,
		sessionsService:  sessionsService,
		documentsService: documentsService,
	}
}
