package httpx

import (
	"errors"
	"net/http"

	"github.com/hamid08/xerr"
)

func Map(err error) (int, *ApiError) {
	if err == nil {
		return http.StatusOK, nil
	}

	var xe *xerr.Error

	if errors.As(err, &xe) {
		return statusCode(xe.Type), &ApiError{
			Type:    string(xe.Type),
			Message: xe.Message,
			Meta:    xe.Meta,
		}
	}

	return http.StatusInternalServerError, &ApiError{
		Type:    string(xerr.Internal),
		Message: err.Error(),
	}
}

func statusCode(t xerr.ErrorType) int {
	switch t {
	case xerr.Validation:
		return http.StatusBadRequest
	case xerr.Unauthorized:
		return http.StatusUnauthorized
	case xerr.Forbidden:
		return http.StatusForbidden
	case xerr.NotFound:
		return http.StatusNotFound
	case xerr.Conflict:
		return http.StatusConflict
	default:
		return http.StatusInternalServerError
	}
}
