package xerr

import "errors"

func New(err error) *Error {
	if err == nil {
		return nil
	}

	return &Error{
		Type:    Internal,
		Message: err.Error(),
		Err:     err,
		Stack:   callers(),
	}
}

func Wrap(err error, t ErrorType, message string) error {
	if err == nil {
		return nil
	}

	return &Error{
		Type:    t,
		Message: message,
		Err:     err,
		Stack:   callers(),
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

func Is(err error, target error) bool {
	return errors.Is(err, target)
}

func As(err error, target any) bool {
	return errors.As(err, target)
}
