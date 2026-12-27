package handlers

import (
	"github.com/labstack/echo/v4"

	"github.com/leonid6372/docs-service/internal/http/resp"
)

func (h *Handlers) CreateDocument(c echo.Context) error {
	return resp.OK(c, nil, nil)
}

func (h *Handlers) GetDocumentByID(c echo.Context) error {
	return resp.OK(c, nil, nil)
}

func (h *Handlers) GetDocumentMetaByID(c echo.Context) error {
	return resp.OK(c, nil, nil)
}

func (h *Handlers) DeleteDocumentByID(c echo.Context) error {
	return resp.OK(c, nil, nil)
}
