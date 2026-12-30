package handlers

import (
	"errors"
	"net/http"

	"github.com/labstack/echo/v4"

	"github.com/leonid6372/docs-service/internal/domains"
	"github.com/leonid6372/docs-service/internal/domains/apperrs"
	"github.com/leonid6372/docs-service/internal/http/middlewares"
	"github.com/leonid6372/docs-service/internal/http/requests"
	"github.com/leonid6372/docs-service/internal/http/responses"
	"github.com/leonid6372/docs-service/internal/repositories/postgres"
)

// @Summary Lists an owner's documents visible to the signed-in user.
// @Tags Documents
// @Description Omit login to list your own documents. For another login, only public documents and those shared with you are returned.
// @Description To filter by exact match, supply both key and value. Supported keys are name, id (UUID) and created_at (RFC3339 timestamp).
// @Produce json
// @Param token query string true "Session token"
// @Param limit query int true "Maximum number of documents" minimum(1)
// @Param login query string false "Document owner's login"
// @Param key query string false "Filter field, required with value" Enums(name,id,created_at)
// @Param value query string false "Exact match, required with key"
// @Success 200 {object} object{data=domains.DocumentsList} "Document metadata, newest first"
// @Failure 400 {object} object{error=responses.errorBody} "Invalid request, limit or filter"
// @Failure 401 {object} object{error=responses.errorBody} "Missing, invalid or expired session token"
// @Failure 404 {object} object{error=responses.errorBody} "Document owner not found"
// @Failure 500 {object} object{error=responses.errorBody} "Internal server error"
// @Router /api/docs [get]
// @Router /api/docs [head]
func (h *Handlers) GetDocumentsList(c echo.Context) error {
	ctx := c.Request().Context()
	req := new(requests.ListRequest)

	if err := c.Bind(req); err != nil {
		return responses.ErrorFrom(c, apperrs.ErrRequestValidation)
	}

	if err := c.Validate(req); err != nil {
		return responses.ErrorFrom(c, apperrs.ErrRequestValidation)
	}

	userID, err := middlewares.Authenticate(c, h.sessionsService, req.Token)
	if err != nil {
		return responses.ErrorFrom(c, err)
	}

	withFilter := (req.Key != "" && req.Value != "")

	list, err := h.documentsService.GetDocumentsList(ctx, userID, &domains.ListParams{
		Login:      req.Login,
		WithFilter: withFilter,
		Key:        req.Key,
		Value:      req.Value,
		Limit:      req.Limit,
	})
	if errors.Is(err, postgres.ErrNotFound) {
		return responses.ErrorFrom(c, apperrs.ErrNotFound)
	}
	if errors.Is(err, postgres.ErrFilterKey) {
		return responses.ErrorFrom(c, apperrs.ErrFilterKey)
	}
	if err != nil {
		return responses.ErrorFrom(c, err)
	}

	if c.Request().Method == http.MethodHead {
		c.Response().Header().Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
		return c.NoContent(http.StatusOK)
	}

	return responses.OK(c, nil, list)
}
