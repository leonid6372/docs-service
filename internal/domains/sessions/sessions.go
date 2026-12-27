package sessions

import "github.com/leonid6372/docs-service/internal/domains"

type Service struct {
	AdminToken string

	tokenTTL     int
	sessionsRepo domains.SessionsRepo
}

func NewService(adminToken string, tokenTTL int, sessionsRepo domains.SessionsRepo) *Service {
	return &Service{
		AdminToken:   adminToken,
		tokenTTL:     tokenTTL,
		sessionsRepo: sessionsRepo,
	}
}
