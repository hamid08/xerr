package xerr

type ErrorType string

type Error struct {
	Type    ErrorType
	Message string
	Err     error
}

func (e *Error) Error() string {
	return string(e.Type) + ": " + e.Message
}
