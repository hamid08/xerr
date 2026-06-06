package xerr

import "errors"

func ValidationError(message string) error {
	return Wrap(
		errors.New(message),
		Validation,
		message,
	)
}

func UnauthorizedError(message string) error {
	return Wrap(
		errors.New(message),
		Unauthorized,
		message,
	)
}

func ForbiddenError(message string) error {
	return Wrap(
		errors.New(message),
		Forbidden,
		message,
	)
}

func NotFoundError(message string) error {
	return Wrap(
		errors.New(message),
		NotFound,
		message,
	)
}

func ConflictError(message string) error {
	return Wrap(
		errors.New(message),
		Conflict,
		message,
	)
}

func InternalError(err error) error {
	return Wrap(
		err,
		Internal,
		err.Error(),
	)
}

func WrapValidation(err error, message string) error {
	return Wrap(err, Validation, message)
}

func WrapUnauthorized(err error, message string) error {
	return Wrap(err, Unauthorized, message)
}

func WrapForbidden(err error, message string) error {
	return Wrap(err, Forbidden, message)
}

func WrapNotFound(err error, message string) error {
	return Wrap(err, NotFound, message)
}

func WrapConflict(err error, message string) error {
	return Wrap(err, Conflict, message)
}

func WrapInternal(err error, message string) error {
	return Wrap(err, Internal, message)
}
