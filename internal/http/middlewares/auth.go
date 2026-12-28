package middlewares

import (
	"errors"

	"github.com/labstack/echo/v4"

	"github.com/leonid6372/docs-service/internal/domains/apperrs"
	"github.com/leonid6372/docs-service/internal/domains/sessions"
	"github.com/leonid6372/docs-service/internal/http/requests"
	"github.com/leonid6372/docs-service/internal/http/responses"
	"github.com/leonid6372/docs-service/internal/repositories/postgres"
)

const userIDKey = "userID"

func AuthMW(sessions *sessions.Service) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			ctx := c.Request().Context()
			req := new(requests.TokenRequest)

			if err := c.Bind(req); err != nil {
				return responses.ErrorFrom(c, apperrs.ErrUnauthorized)
			}

			if err := c.Validate(req); err != nil {
				return responses.ErrorFrom(c, apperrs.ErrUnauthorized)
			}

			userID, isExpired, err := sessions.CheckToken(ctx, req.Token)
			if errors.Is(err, postgres.ErrNotFound) {
				return responses.ErrorFrom(c, apperrs.ErrUnauthorized)
			}
			if err != nil {
				return responses.ErrorFrom(c, apperrs.ErrInternal)
			}

			if isExpired {
				return responses.ErrorFrom(c, apperrs.ErrTokenExpired)
			}

			c.Set(userIDKey, userID)

			return next(c)
		}
	}
}
