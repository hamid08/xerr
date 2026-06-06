package xerr

func New(err error) *Error {
	if err == nil {
		return nil
	}

	return &Error{
		Type:    Internal,
		Message: err.Error(),
		Err:     err,
	}
}

func Wrap(
	err error,
	t ErrorType,
	message string,
) error {

	if err == nil {
		return nil
	}

	return &Error{
		Type:    t,
		Message: message,
		Err:     err,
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
