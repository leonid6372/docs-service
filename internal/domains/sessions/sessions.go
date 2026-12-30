package sessions

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"time"

	"github.com/leonid6372/docs-service/internal/domains"
	"github.com/leonid6372/docs-service/pkg/errs"
)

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

func (s *Service) CreateUserToken(ctx context.Context, userID int) (string, error) {
	token, digest, err := generateBase64Token()
	if err != nil {
		return "", errs.NewStack(err)
	}

	if err := s.sessionsRepo.CreateSession(ctx, &domains.Session{
		TokenDigest: digest,
		UserID:      userID,
		ExpiresAt:   time.Now().UTC().Add(time.Duration(s.tokenTTL) * time.Second),
	}); err != nil {
		return "", errs.NewStack(err)
	}

	return token, nil
}

func generateBase64Token() (string, []byte, error) {
	bytes := make([]byte, 18)
	if _, err := rand.Read(bytes); err != nil {
		return "", nil, errs.NewStack(err)
	}
	token := base64.RawURLEncoding.EncodeToString(bytes)
	digest := sha256.Sum256([]byte(token))
	return token, digest[:], nil
}

func (s *Service) CheckToken(ctx context.Context, token string) (int, bool, error) {
	digest := digestToken(token)

	sess, err := s.sessionsRepo.GetSessionByDigest(ctx, digest)
	if err != nil {
		return 0, false, errs.NewStack(err)
	}

	if time.Now().UTC().After(sess.ExpiresAt) {
		return sess.UserID, true, nil
	}

	return sess.UserID, false, nil
}

func (s *Service) Logout(ctx context.Context, token string) error {
	digest := digestToken(token)

	if err := s.sessionsRepo.DeleteSessionByDigest(ctx, digest); err != nil {
		return errs.NewStack(err)
	}

	return nil
}

func digestToken(raw string) []byte {
	sum := sha256.Sum256([]byte(raw))
	return sum[:]
}
