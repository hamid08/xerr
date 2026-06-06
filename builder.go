package xerr

func New(err error) *Error {
	return &Error{
		Err:     err,
		Message: err.Error(),
		Type:    Internal,
	}
}

func (e *Error) WithType(t ErrorType) *Error {
	e.Type = t
	return e
}

func (e *Error) WithMessage(msg string) *Error {
	e.Message = msg
	return e
}
