package handlers

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"

	"github.com/leonid6372/docs-service/internal/domains"
	"github.com/leonid6372/docs-service/internal/domains/apperrs"
	"github.com/leonid6372/docs-service/internal/http/middlewares"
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
		return responses.ErrorFrom(c, err)
	}

	if isExpired {
		return responses.ErrorFrom(c, apperrs.ErrTokenExpired)
	}

	rawFile, err := c.FormFile("file")
	if err != nil {
		return responses.Error(c, 40003, http.StatusBadRequest, err.Error())
	}

	if rawFile.Size > h.documentsService.MaxFileSize*1024*1024 {
		return responses.ErrorFrom(c, apperrs.ErrFileTooLarge)
	}

	src, err := rawFile.Open()
	if err != nil {
		return err
	}
	defer src.Close()

	file, err := io.ReadAll(src)
	if err != nil {
		return err
	}

	if err := h.documentsService.CreateDocument(ctx, &domains.Document{
		UserID:   userID,
		Name:     form.Meta.Name,
		IsPublic: form.Meta.IsPublic,
		IsFile:   form.Meta.IsFile,
		Size:     rawFile.Size,
		Mime:     form.Meta.Mime,
		File:     file,
		JSONBody: form.JSON,
		Grant:    form.Meta.Grant,
	}); err != nil {
		return responses.ErrorFrom(c, err)
	}

	return responses.OK(c, nil, &responses.CreateDocumentData{JSON: form.JSON, File: form.Meta.Name})
}

func (h *Handlers) GetDocumentByID(c echo.Context) error {
	userID := c.Get(middlewares.UserIDKey).(int)
	ctx := c.Request().Context()

	rawID := c.Param("id")
	id, err := uuid.Parse(rawID)
	if err != nil {
		return responses.ErrorFrom(c, apperrs.ErrRequestValidation)
	}

	document, err := h.documentsService.GetDocumentByID(ctx, userID, id, false)
	if errors.Is(err, postgres.ErrNotFound) {
		return responses.ErrorFrom(c, apperrs.ErrNotFound)
	}
	if errors.Is(err, apperrs.ErrForbidden) {
		return responses.ErrorFrom(c, apperrs.ErrForbidden)
	}
	if err != nil {
		return responses.ErrorFrom(c, err)
	}
	c.Response().Header().Set(echo.HeaderContentType, document.Mime)
	c.Response().Header().Set(echo.HeaderLastModified, document.Etag)

	if document.IsFile {
		c.Response().Header().Set(echo.HeaderContentLength, fmt.Sprintf("%d", document.Size))

		if _, err := io.Copy(c.Response().Writer, bytes.NewReader(document.File)); err != nil {
			return responses.ErrorFrom(c, err)
		}

		return responses.OK(c, nil, nil)

	} else {
		return responses.OK(c, nil, document.JSONBody)
	}
}

func (h *Handlers) GetDocumentMetaByID(c echo.Context) error {
	userID := c.Get(middlewares.UserIDKey).(int)
	ctx := c.Request().Context()

	rawID := c.Param("id")
	id, err := uuid.Parse(rawID)
	if err != nil {
		return responses.ErrorFrom(c, apperrs.ErrRequestValidation)
	}

	document, err := h.documentsService.GetDocumentByID(ctx, userID, id, true)
	if errors.Is(err, postgres.ErrNotFound) {
		return responses.ErrorFrom(c, apperrs.ErrNotFound)
	}
	if errors.Is(err, apperrs.ErrForbidden) {
		return responses.ErrorFrom(c, apperrs.ErrForbidden)
	}
	if err != nil {
		return responses.ErrorFrom(c, err)
	}
	c.Response().Header().Set(echo.HeaderContentType, document.Mime)
	c.Response().Header().Set(echo.HeaderLastModified, document.Etag)

	if document.IsFile {
		c.Response().Header().Set(echo.HeaderContentLength, fmt.Sprintf("%d", document.Size))
	}

	return responses.OK(c, nil, nil)
}

func (h *Handlers) DeleteDocumentByID(c echo.Context) error {
	userID := c.Get(middlewares.UserIDKey).(int)
	ctx := c.Request().Context()

	rawID := c.Param("id")
	id, err := uuid.Parse(rawID)
	if err != nil {
		return responses.ErrorFrom(c, apperrs.ErrRequestValidation)
	}

	err = h.documentsService.DeleteDocumentByID(ctx, userID, id)
	if errors.Is(err, postgres.ErrNotFound) {
		return responses.ErrorFrom(c, apperrs.ErrNotFound)
	}
	if errors.Is(err, apperrs.ErrForbidden) {
		return responses.ErrorFrom(c, apperrs.ErrForbidden)
	}
	if err != nil {
		return responses.ErrorFrom(c, err)
	}

	return responses.OK(c, nil, nil)
}
