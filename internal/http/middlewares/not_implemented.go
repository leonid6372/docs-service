package middlewares

import (
	"github.com/labstack/echo/v4"

	"github.com/leonid6372/docs-service/internal/domains/apperrs"
	"github.com/leonid6372/docs-service/internal/http/responses"
)

func NotImplemented() echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			err := next(c)

			if err == echo.ErrNotFound && !c.Response().Committed {
				return responses.ErrorFrom(c, nil, apperrs.ErrNotImplemented)
			}

			return err
		}
	}
}
