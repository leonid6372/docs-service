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
	ErrValidation = &AppError{code: 40001, text: "request validation failed", httpStatus: 400}
	ErrForbidden  = &AppError{code: 40301, text: "forbidden", httpStatus: 403}
	ErrNotFound   = &AppError{code: 40401, text: "resource not found", httpStatus: 404}
)
