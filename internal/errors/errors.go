package errors

type AppError interface {
	GetCode() int
	GetMessage() string
}

type DefaultAppError struct {
	Code    int
	Message string
}

func (e *DefaultAppError) GetCode() int {
	return e.Code
}

func (e *DefaultAppError) GetMessage() string {
	return e.Message
}

func New(code int, message string) AppError {
	return &DefaultAppError{Code: code, Message: message}
}
