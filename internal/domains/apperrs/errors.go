package apperrs

type AppError struct {
	code       int
	text       string
	httpStatus int
}

func NewError(code, httpStatus int, text string) *AppError {
	return &AppError{code: code, text: text, httpStatus: httpStatus}
}

func (e *AppError) Error() string   { return e.text }
func (e *AppError) Code() int       { return e.code }
func (e *AppError) Text() string    { return e.text }
func (e *AppError) HTTPStatus() int { return e.httpStatus }

var (
	ErrRequestValidation = &AppError{code: 40001, text: "request validation failed", httpStatus: 400}
	ErrLoginDuplicate    = &AppError{code: 40002, text: "login duplicate", httpStatus: 400}
	// code: 40003 reserved for retrieving file failed with original error text
	ErrFileTooLarge  = &AppError{code: 40004, text: "file too large", httpStatus: 400}
	ErrInvalidFilter = &AppError{code: 40005, text: "invalid filter", httpStatus: 400}

	ErrUnauthorized = &AppError{code: 40101, text: "unauthorized", httpStatus: 401}
	ErrTokenExpired = &AppError{code: 40102, text: "token expired", httpStatus: 401}

	ErrForbidden = &AppError{code: 40301, text: "forbidden", httpStatus: 403}

	ErrNotFound = &AppError{code: 40401, text: "resource not found", httpStatus: 404}

	ErrNotImplemented = &AppError{code: 50101, text: "endpoint not implemented", httpStatus: 501}
)
