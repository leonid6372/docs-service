package middlewares

import (
	"github.com/labstack/echo/v4"

	"github.com/leonid6372/docs-service/internal/domains/sessions"
)

func Auth(service *sessions.Service) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {

			return next(c)
		}
	}
}
