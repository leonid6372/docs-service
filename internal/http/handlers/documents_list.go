package handlers

import (
	"github.com/labstack/echo/v4"

	"github.com/leonid6372/docs-service/internal/http/resp"
)

func (h *Handlers) GetDocumentsList(c echo.Context) error {
	return resp.OK(c, nil, nil)
}

func (h *Handlers) GetDocumentsListMeta(c echo.Context) error {
	return resp.OK(c, nil, nil)
}
