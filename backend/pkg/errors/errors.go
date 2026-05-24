package errors

type Error struct {
	Code    int
	Message string
}

func (err *Error) Error() string {
	return err.Message
}

func New(code int, message string) *Error {
	return &Error{Code: code, Message: message}
}
