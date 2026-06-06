package xerr

import "errors"

func ValidationError(msg string) error {
	return Wrap(errors.New(msg), Validation, msg)
}

func UnauthorizedError(msg string) error {
	return Wrap(errors.New(msg), Unauthorized, msg)
}

func ForbiddenError(msg string) error {
	return Wrap(errors.New(msg), Forbidden, msg)
}

func NotFoundError(msg string) error {
	return Wrap(errors.New(msg), NotFound, msg)
}

func ConflictError(msg string) error {
	return Wrap(errors.New(msg), Conflict, msg)
}

func InternalError(err error) error {
	if err == nil {
		return nil
	}
	return Wrap(err, Internal, err.Error())
}
