package handlers

import (
	"encoding/json"
	"errors"
	"io"
	"mime"
	"mime/multipart"
	"net/http"
	"strconv"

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
	req := c.Request()
	maxSize := h.documentsService.MaxFileSize << 20

	// Bound multipart parsing (including temporary files) before opening the upload.
	req.Body = http.MaxBytesReader(c.Response(), req.Body, maxSize+(1<<20))

	mediaType, _, err := mime.ParseMediaType(req.Header.Get(echo.HeaderContentType))
	if err != nil {
		return responses.ErrorFrom(c, apperrs.ErrRequestValidation)
	}

	switch mediaType {
	case echo.MIMEMultipartForm:
		err = req.ParseMultipartForm(8 << 20)
	case echo.MIMEApplicationForm:
		err = req.ParseForm()
	default:
		return responses.ErrorFrom(c, apperrs.ErrRequestValidation)
	}
	if err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) || errors.Is(err, multipart.ErrMessageTooLarge) {
			return responses.ErrorFrom(c, apperrs.ErrFileTooLarge)
		}
		return responses.ErrorFrom(c, apperrs.ErrRequestValidation)
	}

	var meta requests.DocumentMeta
	if err := json.Unmarshal([]byte(req.PostForm.Get("meta")), &meta); err != nil {
		return responses.ErrorFrom(c, apperrs.ErrRequestValidation)
	}

	form := &requests.CreateDocumentForm{Meta: &meta, JSON: json.RawMessage(req.PostForm.Get("json"))}
	if err := c.Validate(form); err != nil {
		return responses.ErrorFrom(c, apperrs.ErrRequestValidation)
	}

	userID, err := middlewares.Authenticate(c, h.sessionsService, meta.Token)
	if err != nil {
		return responses.ErrorFrom(c, err)
	}

	document := &domains.Document{
		UserID: userID, Name: meta.Name, IsPublic: meta.IsPublic, IsFile: meta.IsFile, Grant: meta.Grant,
	}
	data := &responses.CreateDocumentData{}
	if meta.IsFile {
		if req.MultipartForm == nil || len(req.MultipartForm.File["file"]) != 1 {
			return responses.Error(c, http.StatusBadRequest, 40003, "expected one file")
		}

		file := req.MultipartForm.File["file"][0]
		if file.Size > maxSize {
			return responses.ErrorFrom(c, apperrs.ErrFileTooLarge)
		}

		src, err := file.Open()
		if err != nil {
			return responses.ErrorFrom(c, err)
		}
		defer src.Close()

		document.File, err = io.ReadAll(src)
		if err != nil {
			return responses.ErrorFrom(c, err)
		}

		document.Size, document.Mime = file.Size, meta.Mime
		data.File = meta.Name
	} else {
		if req.MultipartForm != nil && len(req.MultipartForm.File) != 0 {
			return responses.ErrorFrom(c, apperrs.ErrRequestValidation)
		}

		document.JSONBody, document.Mime = form.JSON, echo.MIMEApplicationJSON
		document.Size = int64(len(form.JSON))
		data.JSON = form.JSON
	}

	if err := h.documentsService.CreateDocument(ctx, document); err != nil {
		return responses.ErrorFrom(c, err)
	}

	return responses.OK(c, nil, data)
}

func (h *Handlers) GetDocumentByID(c echo.Context) error {
	userID := c.Get(middlewares.UserIDKey).(int)
	head := c.Request().Method == http.MethodHead
	ctx := c.Request().Context()

	rawID := c.Param("id")
	id, err := uuid.Parse(rawID)
	if err != nil {
		return responses.ErrorFrom(c, apperrs.ErrRequestValidation)
	}

	document, err := h.documentsService.GetDocumentByID(ctx, userID, id, head)
	if errors.Is(err, postgres.ErrNotFound) {
		return responses.ErrorFrom(c, apperrs.ErrNotFound)
	}
	if errors.Is(err, apperrs.ErrForbidden) {
		return responses.ErrorFrom(c, apperrs.ErrForbidden)
	}
	if err != nil {
		return responses.ErrorFrom(c, err)
	}

	header := c.Response().Header()
	header.Set(echo.HeaderContentType, document.Mime)
	header.Set("ETag", strconv.Quote(document.Etag))
	header.Set(echo.HeaderLastModified, document.UpdatedAt.UTC().Format(http.TimeFormat))
	if document.IsFile {
		header.Set(echo.HeaderContentLength, strconv.FormatInt(document.Size, 10))
	}

	if head {
		return c.NoContent(http.StatusOK)
	}

	if document.IsFile {
		return c.Blob(http.StatusOK, document.Mime, document.File)
	}

	return responses.OK(c, nil, document.JSONBody)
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
