package handlers

import (
	"github.com/labstack/echo/v4"

	"github.com/leonid6372/docs-service/internal/http/resp"
)

func (h *Handlers) Register(c echo.Context) error {
	return resp.OK(c, nil, nil)
}

func (h *Handlers) Login(c echo.Context) error {
	return resp.OK(c, nil, nil)
}

func (h *Handlers) Logout(c echo.Context) error {
	return resp.OK(c, nil, nil)
}
