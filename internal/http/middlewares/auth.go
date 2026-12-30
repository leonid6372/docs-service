package middlewares

import (
	"errors"
	"net/http"

	"github.com/labstack/echo/v4"

	"github.com/leonid6372/docs-service/internal/domains/apperrs"
	"github.com/leonid6372/docs-service/internal/domains/sessions"
	"github.com/leonid6372/docs-service/internal/http/requests"
	"github.com/leonid6372/docs-service/internal/http/responses"
	"github.com/leonid6372/docs-service/internal/repositories/postgres"
	"github.com/leonid6372/docs-service/pkg/errs"
)

const UserIDKey = "userID"

// Authenticate accepts the token from an already bound request.
func Authenticate(c echo.Context, sessions *sessions.Service, token string) (int, error) {
	if token == "" {
		return 0, apperrs.ErrUnauthorized
	}

	userID, expired, err := sessions.CheckToken(c.Request().Context(), token)
	if errors.Is(err, postgres.ErrNotFound) {
		return 0, apperrs.ErrUnauthorized
	}
	if err != nil {
		return 0, errs.NewStack(err)
	}
	if expired {
		return 0, apperrs.ErrTokenExpired
	}

	return userID, nil
}

func AuthMW(sessions *sessions.Service) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			var req requests.TokenRequest
			switch c.Request().Method {
			case http.MethodGet, http.MethodHead:
				req.Token = c.QueryParam("token")
			default:
				if err := c.Bind(&req); err != nil {
					return responses.ErrorFrom(c, err, apperrs.ErrUnauthorized)
				}
			}

			userID, err := Authenticate(c, sessions, req.Token)
			if err != nil {
				return responses.ErrorFrom(c, err, err)
			}

			c.Set(UserIDKey, userID)

			return next(c)
		}
	}
}
