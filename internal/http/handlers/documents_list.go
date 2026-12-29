package handlers

import (
	"errors"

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
// @Accept json
// @Produce json
// @Param body body requests.ListRequest true "Session token and positive limit are required. Owner login and filter are optional."
// @Success 200 {object} object{data=domains.DocumentsList} "Document metadata, newest first"
// @Failure 400 {object} object{error=responses.errorBody} "Invalid request, limit or filter"
// @Failure 401 {object} object{error=responses.errorBody} "Missing, invalid or expired session token"
// @Failure 404 {object} object{error=responses.errorBody} "Document owner not found"
// @Failure 500 {object} object{error=responses.errorBody} "Internal server error"
// @Router /api/docs [get]
func (h *Handlers) GetDocumentsList(c echo.Context) error {
	ctx := c.Request().Context()
	req := new(requests.ListRequest)

	if err := c.Bind(req); err != nil {
		return responses.ErrorFrom(c, apperrs.ErrRequestValidation)
	}

	userID, err := middlewares.Authenticate(c, h.sessionsService, req.Token)
	if err != nil {
		return responses.ErrorFrom(c, err)
	}

	if err := c.Validate(req); err != nil {
		return responses.ErrorFrom(c, apperrs.ErrRequestValidation)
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

	return responses.OK(c, nil, list)
}
