package handlers

import (
	"errors"

	"github.com/labstack/echo/v4"
	"golang.org/x/crypto/bcrypt"

	"github.com/leonid6372/docs-service/internal/domains/apperrs"
	"github.com/leonid6372/docs-service/internal/http/requests"
	"github.com/leonid6372/docs-service/internal/http/responses"
	"github.com/leonid6372/docs-service/internal/repositories/postgres"
)

func (h *Handlers) Register(c echo.Context) error {
	ctx := c.Request().Context()
	req := new(requests.RegisterRequest)

	if err := c.Bind(req); err != nil {
		return responses.ErrorFrom(c, apperrs.ErrRequestValidation)
	}

	if err := c.Validate(req); err != nil {
		return responses.ErrorFrom(c, apperrs.ErrRequestValidation)
	}

	if req.Token != h.sessionsService.AdminToken {
		return responses.ErrorFrom(c, apperrs.ErrForbidden)
	}

	if err := h.usersService.CreateNewUser(ctx, req.Login, req.Password); err != nil {
		if errors.Is(err, postgres.ErrLoginDuplicate) {
			return responses.ErrorFrom(c, apperrs.ErrLoginDuplicate)
		}

		return responses.ErrorFrom(c, err)
	}

	return responses.OK(c, &responses.RegisterResponse{Login: req.Login}, nil)
}

func (h *Handlers) Login(c echo.Context) error {
	ctx := c.Request().Context()
	req := new(requests.LoginRequest)

	if err := c.Bind(req); err != nil {
		return responses.ErrorFrom(c, apperrs.ErrRequestValidation)
	}

	if err := c.Validate(req); err != nil {
		return responses.ErrorFrom(c, apperrs.ErrRequestValidation)
	}

	userID, err := h.usersService.CheckUserPassword(ctx, req.Login, req.Password)
	if errors.Is(err, postgres.ErrNotFound) || errors.Is(err, bcrypt.ErrMismatchedHashAndPassword) {
		return responses.ErrorFrom(c, apperrs.ErrUnauthorized)
	}
	if err != nil {
		return responses.ErrorFrom(c, err)
	}

	token, err := h.sessionsService.CreateUserToken(ctx, userID)
	if err != nil {
		return responses.ErrorFrom(c, err)
	}

	return responses.OK(c, &responses.LoginResponse{Token: token}, nil)
}

func (h *Handlers) Logout(c echo.Context) error {
	ctx := c.Request().Context()
	token := c.Param("token")

	if err := h.sessionsService.Logout(ctx, token); err != nil {
		return responses.ErrorFrom(c, err)
	}

	return responses.OK(c, nil, nil)
}
