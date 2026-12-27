package resp

import (
	"net/http"

	"github.com/labstack/echo/v4"
)

type ErrorBody struct {
	Code int    `json:"code"`
	Text string `json:"text"`
}

type Response struct {
	Error    *ErrorBody `json:"error,omitempty"`
	Response any        `json:"response,omitempty"`
	Data     any        `json:"data,omitempty"`
}

func OK(c echo.Context, response, data any) error {
	return c.JSON(http.StatusOK, Response{
		Response: response,
		Data:     data,
	})
}

func Error(c echo.Context, status, code int, text string) error {
	return c.JSON(status, Response{
		Error: &ErrorBody{Code: code, Text: text},
	})
}

type CodedError interface {
	error
	Code() int
	Text() string
	HTTPStatus() int
}

func ErrorFrom(c echo.Context, err error) error {
	if codeErr, ok := err.(CodedError); ok {
		return Error(c, codeErr.HTTPStatus(), codeErr.Code(), codeErr.Text())
	}
	return Error(c, http.StatusInternalServerError, 500, "nezhdanchik")
}
