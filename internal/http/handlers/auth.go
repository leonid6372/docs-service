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

// @Summary Creates a user account using an admin token.
// @Tags Authentication
// @Description The login must contain at least 8 characters and use only ASCII letters and digits.
// @Description The password must be 8 to 72 bytes long and include an uppercase letter, a lowercase letter, a digit and a symbol.
// @Accept json
// @Produce json
// @Param body body requests.RegisterRequest true "Admin token (token), login and password (pswd)"
// @Success 200 {object} object{response=responses.RegisterResponse} "Registered user's login"
// @Failure 400 {object} object{error=responses.errorBody} "Invalid request or login already taken"
// @Failure 403 {object} object{error=responses.errorBody} "Invalid admin token"
// @Failure 500 {object} object{error=responses.errorBody} "Internal server error"
// @Router /api/register [post]
func (h *Handlers) Register(c echo.Context) error {
	ctx := c.Request().Context()
	req := new(requests.RegisterRequest)

	if err := c.Bind(req); err != nil {
		return responses.ErrorFrom(c, err, apperrs.ErrRequestValidation)
	}

	if err := c.Validate(req); err != nil {
		return responses.ErrorFrom(c, err, apperrs.ErrRequestValidation)
	}

	if req.Token != h.sessionsService.AdminToken {
		return responses.ErrorFrom(c, nil, apperrs.ErrForbidden)
	}

	if err := h.usersService.CreateNewUser(ctx, req.Login, req.Password); err != nil {
		if errors.Is(err, postgres.ErrLoginDuplicate) {
			return responses.ErrorFrom(c, nil, apperrs.ErrLoginDuplicate)
		}

		return responses.ErrorFrom(c, err, err)
	}

	return responses.OK(c, &responses.RegisterResponse{Login: req.Login}, nil)
}

// @Summary Authenticates a user and returns a session token.
// @Tags Authentication
// @Description Both fields are required. The password must be at most 72 bytes long.
// @Accept json
// @Produce json
// @Param body body requests.LoginRequest true "Login and password (pswd)"
// @Success 200 {object} object{response=responses.LoginResponse} "Session token"
// @Failure 400 {object} object{error=responses.errorBody} "Invalid request"
// @Failure 401 {object} object{error=responses.errorBody} "Incorrect login or password"
// @Failure 500 {object} object{error=responses.errorBody} "Internal server error"
// @Router /api/auth [post]
func (h *Handlers) Login(c echo.Context) error {
	ctx := c.Request().Context()
	req := new(requests.LoginRequest)

	if err := c.Bind(req); err != nil {
		return responses.ErrorFrom(c, err, apperrs.ErrRequestValidation)
	}

	if err := c.Validate(req); err != nil {
		return responses.ErrorFrom(c, err, apperrs.ErrRequestValidation)
	}

	userID, err := h.usersService.CheckUserPassword(ctx, req.Login, req.Password)
	if errors.Is(err, postgres.ErrNotFound) || errors.Is(err, bcrypt.ErrMismatchedHashAndPassword) {
		return responses.ErrorFrom(c, nil, apperrs.ErrUnauthorized)
	}
	if err != nil {
		return responses.ErrorFrom(c, err, err)
	}

	token, err := h.sessionsService.CreateUserToken(ctx, userID)
	if err != nil {
		return responses.ErrorFrom(c, err, err)
	}

	return responses.OK(c, &responses.LoginResponse{Token: token}, nil)
}

// @Summary Invalidates a session token.
// @Tags Authentication
// @Description Logout succeeds even if the token does not match an existing session.
// @Produce json
// @Param token path string true "Session token returned by login"
// @Success 200 {object} object "Empty JSON object"
// @Failure 500 {object} object{error=responses.errorBody} "Internal server error"
// @Router /api/auth/{token} [post]
func (h *Handlers) Logout(c echo.Context) error {
	ctx := c.Request().Context()
	token := c.Param("token")
	if token == "" {
		return responses.ErrorFrom(c, nil, apperrs.ErrRequestValidation)
	}

	if err := h.sessionsService.Logout(ctx, token); err != nil {
		return responses.ErrorFrom(c, err, err)
	}

	return responses.OK(c, nil, nil)
}
