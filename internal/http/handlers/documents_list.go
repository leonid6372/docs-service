package handlers

import (
	"github.com/labstack/echo/v4"

	"github.com/leonid6372/docs-service/internal/http/responses"
)

func (h *Handlers) GetDocumentsList(c echo.Context) error {
	return responses.OK(c, nil, nil)
}

func (h *Handlers) GetDocumentsListMeta(c echo.Context) error {
	return responses.OK(c, nil, nil)
}
