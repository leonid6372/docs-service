package handlers

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/labstack/echo/v4"

	"github.com/leonid6372/docs-service/internal/domains"
	"github.com/leonid6372/docs-service/internal/domains/apperrs"
	"github.com/leonid6372/docs-service/internal/http/requests"
	"github.com/leonid6372/docs-service/internal/http/responses"
	"github.com/leonid6372/docs-service/internal/repositories/postgres"
)

func (h *Handlers) CreateDocument(c echo.Context) error {
	ctx := c.Request().Context()

	metaRaw := c.FormValue("meta")
	if metaRaw == "" {
		return responses.ErrorFrom(c, apperrs.ErrRequestValidation)
	}

	meta := new(requests.DocumentMeta)
	if err := json.Unmarshal([]byte(metaRaw), &meta); err != nil {
		return responses.ErrorFrom(c, apperrs.ErrRequestValidation)
	}

	jsonRaw := c.FormValue("json")

	form := &requests.CreateDocumentForm{
		Meta: meta,
		JSON: json.RawMessage(jsonRaw),
	}

	if err := c.Validate(form); err != nil {
		return responses.ErrorFrom(c, apperrs.ErrRequestValidation)
	}

	userID, isExpired, err := h.sessionsService.CheckToken(ctx, meta.Token)
	if errors.Is(err, postgres.ErrNotFound) {
		return responses.ErrorFrom(c, apperrs.ErrUnauthorized)
	}
	if err != nil {
		return responses.ErrorFrom(c, apperrs.ErrInternal)
	}

	if isExpired {
		return responses.ErrorFrom(c, apperrs.ErrTokenExpired)
	}

	file, err := c.FormFile("file")
	if err != nil {
		return responses.Error(c, 40003, http.StatusBadRequest, err.Error())
	}

	src, err := file.Open()
	if err != nil {
		return err
	}
	defer src.Close()

	if err := h.documentsService.CreateDocument(ctx, &domains.Document{
		UserID:   userID,
		Name:     form.Meta.Name,
		IsPublic: form.Meta.IsPublic,
		IsFile:   form.Meta.IsFile,
		Size:     file.Size,
		Mime:     form.Meta.Mime,
		JSONBody: form.JSON,
		Grant:    form.Meta.Grant,
	}, src); err != nil {
		return responses.ErrorFrom(c, apperrs.ErrInternal)
	}

	return responses.OK(c, nil, &responses.CreateDocumentData{JSON: form.JSON, File: form.Meta.Name})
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
