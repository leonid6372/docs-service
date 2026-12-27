package sessions

import "github.com/leonid6372/docs-service/internal/domains"

type Service struct {
	adminToken   string
	tokenTTL     int
	sessionsRepo domains.SessionsRepo
}

func NewService(adminToken string, tokenTTL int, sessionsRepo domains.SessionsRepo) *Service {
	return &Service{
		adminToken:   adminToken,
		tokenTTL:     tokenTTL,
		sessionsRepo: sessionsRepo,
	}
}
