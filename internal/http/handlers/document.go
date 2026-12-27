package handlers

import (
	"github.com/labstack/echo/v4"

	"github.com/leonid6372/docs-service/internal/http/responses"
)

func (h *Handlers) CreateDocument(c echo.Context) error {
	return responses.OK(c, nil, nil)
}

func (h *Handlers) GetDocumentByID(c echo.Context) error {
	return responses.OK(c, nil, nil)
}

func (h *Handlers) GetDocumentMetaByID(c echo.Context) error {
	return responses.OK(c, nil, nil)
}

func (h *Handlers) DeleteDocumentByID(c echo.Context) error {
	return responses.OK(c, nil, nil)
}
