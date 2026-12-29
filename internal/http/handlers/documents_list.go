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
