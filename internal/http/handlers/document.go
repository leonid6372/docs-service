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

// @Summary Stores a JSON document or an uploaded file.
// @Tags Documents
// @Description Send metadata as a JSON string in the meta field. Include exactly one of json or file.
// @Description For uploads, use multipart/form-data and set file to true and mime to the file's media type in meta.
// @Accept mpfd,x-www-form-urlencoded
// @Produce json
// @Param meta formData string true "JSON metadata with name, session token, file flag, optional public flag and grant list of user logins" example({"name":"notes","token":"session-token","file":false,"public":false,"grant":["reader01"]})
// @Param json formData string false "JSON content, required when meta.file is false" example({"text":"Hello"})
// @Param file formData file false "Single file, required when meta.file is true"
// @Success 200 {object} object{data=object{json=any,file=string}} "Submitted JSON content or file name"
// @Failure 400 {object} object{error=responses.errorBody} "Invalid form or upload exceeds the size limit"
// @Failure 401 {object} object{error=responses.errorBody} "Missing, invalid or expired session token"
// @Failure 500 {object} object{error=responses.errorBody} "Internal server error"
// @Router /api/docs [post]
func (h *Handlers) CreateDocument(c echo.Context) error {
	ctx := c.Request().Context()
	req := c.Request()
	maxSize := h.documentsService.MaxFileSize << 20

	// Bound multipart parsing (including temporary files) before opening the upload.
	req.Body = http.MaxBytesReader(c.Response(), req.Body, maxSize+(1<<20))

	mediaType, _, err := mime.ParseMediaType(req.Header.Get(echo.HeaderContentType))
	if err != nil {
		return responses.ErrorFrom(c, err, apperrs.ErrRequestValidation)
	}

	switch mediaType {
	case echo.MIMEMultipartForm:
		err = req.ParseMultipartForm(8 << 20)
	case echo.MIMEApplicationForm:
		err = req.ParseForm()
	default:
		return responses.ErrorFrom(c, err, apperrs.ErrRequestValidation)
	}
	if err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) || errors.Is(err, multipart.ErrMessageTooLarge) {
			return responses.ErrorFrom(c, nil, apperrs.ErrFileTooLarge)
		}
		return responses.ErrorFrom(c, err, apperrs.ErrRequestValidation)
	}

	var meta requests.DocumentMeta
	if err := json.Unmarshal([]byte(req.PostForm.Get("meta")), &meta); err != nil {
		return responses.ErrorFrom(c, err, apperrs.ErrRequestValidation)
	}

	form := &requests.CreateDocumentForm{Meta: &meta, JSON: json.RawMessage(req.PostForm.Get("json"))}
	if err := c.Validate(form); err != nil {
		return responses.ErrorFrom(c, err, apperrs.ErrRequestValidation)
	}

	userID, err := middlewares.Authenticate(c, h.sessionsService, meta.Token)
	if err != nil {
		return responses.ErrorFrom(c, err, err)
	}

	document := &domains.Document{
		UserID: userID, Name: meta.Name, IsPublic: meta.IsPublic, IsFile: meta.IsFile, LoginsGrant: meta.LoginsGrant,
	}
	data := &responses.CreateDocumentData{}
	if meta.IsFile {
		if req.MultipartForm == nil || len(req.MultipartForm.File["file"]) != 1 {
			return responses.Error(c, http.StatusBadRequest, 40003, "expected one file")
		}

		file := req.MultipartForm.File["file"][0]
		if file.Size > maxSize {
			return responses.ErrorFrom(c, nil, apperrs.ErrFileTooLarge)
		}

		src, err := file.Open()
		if err != nil {
			return responses.ErrorFrom(c, err, err)
		}
		defer src.Close()

		document.File, err = io.ReadAll(src)
		if err != nil {
			return responses.ErrorFrom(c, err, err)
		}

		document.Size, document.Mime = file.Size, meta.Mime
		data.File = meta.Name
	} else {
		if req.MultipartForm != nil && len(req.MultipartForm.File) != 0 {
			return responses.ErrorFrom(c, nil, apperrs.ErrRequestValidation)
		}

		document.JSONBody, document.Mime = form.JSON, echo.MIMEApplicationJSON
		document.Size = int64(len(form.JSON))
		data.JSON = form.JSON
	}

	err = h.documentsService.CreateDocument(ctx, document)
	if errors.Is(err, postgres.ErrInvalidUserID) {
		return responses.ErrorFrom(c, nil, apperrs.ErrRequestValidation)
	}
	if err != nil {
		return responses.ErrorFrom(c, err, err)
	}

	return responses.OK(c, nil, data)
}

// @Summary Returns a document or just its headers for HEAD requests.
// @Tags Documents
// @Description GET returns JSON content in the data field or raw file bytes with the stored media type.
// @Description HEAD returns the same status and headers without a response body, including on errors.
// @Produce json,octet-stream
// @Param id path string true "Document ID" format(uuid)
// @Param token query string true "Session token"
// @Success 200 {object} object{data=any} "JSON document, raw file bytes, or headers only for HEAD"
// @Header 200 {string} Content-Type "Document media type"
// @Header 200 {string} ETag "Quoted entity tag"
// @Header 200 {string} Last-Modified "Last modification time in HTTP date format"
// @Header 200 {integer} Content-Length "File size in bytes for file documents"
// @Failure 400 {object} object{error=responses.errorBody} "Invalid document UUID"
// @Failure 401 {object} object{error=responses.errorBody} "Missing, invalid or expired session token"
// @Failure 403 {object} object{error=responses.errorBody} "Access to the document denied"
// @Failure 404 {object} object{error=responses.errorBody} "Document not found"
// @Failure 500 {object} object{error=responses.errorBody} "Internal server error"
// @Router /api/docs/{id} [get]
// @Router /api/docs/{id} [head]
func (h *Handlers) GetDocumentByID(c echo.Context) error {
	userID := c.Get(middlewares.UserIDKey).(int)
	head := c.Request().Method == http.MethodHead
	ctx := c.Request().Context()

	rawID := c.Param("id")
	id, err := uuid.Parse(rawID)
	if err != nil {
		return responses.ErrorFrom(c, err, apperrs.ErrRequestValidation)
	}

	document, err := h.documentsService.GetDocumentByID(ctx, userID, id, head)
	if errors.Is(err, postgres.ErrNotFound) {
		return responses.ErrorFrom(c, nil, apperrs.ErrNotFound)
	}
	if errors.Is(err, apperrs.ErrForbidden) {
		return responses.ErrorFrom(c, nil, apperrs.ErrForbidden)
	}
	if err != nil {
		return responses.ErrorFrom(c, err, err)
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
		return responses.ErrorFrom(c, err, apperrs.ErrRequestValidation)
	}

	err = h.documentsService.DeleteDocumentByID(ctx, userID, id)
	if errors.Is(err, postgres.ErrNotFound) {
		return responses.ErrorFrom(c, nil, apperrs.ErrNotFound)
	}
	if errors.Is(err, apperrs.ErrForbidden) {
		return responses.ErrorFrom(c, nil, apperrs.ErrForbidden)
	}
	if err != nil {
		return responses.ErrorFrom(c, err, err)
	}

	return responses.OK(c, nil, nil)
}
