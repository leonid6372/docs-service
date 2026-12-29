package responses

import (
	"errors"
	"net/http"

	"github.com/labstack/echo/v4"
)

type errorBody struct {
	Code int    `json:"code"`
	Text string `json:"text"`
}

type response struct {
	Error    *errorBody `json:"error,omitempty"`
	Response any        `json:"response,omitempty"`
	Data     any        `json:"data,omitempty"`
}

func OK(c echo.Context, resp, data any) error {
	return c.JSON(http.StatusOK, response{
		Response: resp,
		Data:     data,
	})
}

func Error(c echo.Context, status, code int, text string) error {
	if c.Request().Method == http.MethodHead {
		return c.NoContent(status)
	}
	return c.JSON(status, response{
		Error: &errorBody{Code: code, Text: text},
	})
}

type CodedError interface {
	error
	Code() int
	Text() string
	HTTPStatus() int
}

func ErrorFrom(c echo.Context, err error) error {
	var codeErr CodedError
	if errors.As(err, &codeErr) {
		return Error(c, codeErr.HTTPStatus(), codeErr.Code(), codeErr.Text())
	}
	return Error(c, http.StatusInternalServerError, 500, "internal server error")
}
