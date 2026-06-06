package httpx

import (
	"net/http"

	"github.com/hamid08/xerr"
)

func Map(err error) (int, *ApiError) {
	if err == nil {
		return http.StatusOK, nil
	}

	if xe, ok := err.(*xerr.Error); ok {
		return statusCode(xe.Type), &ApiError{
			Type:    string(xe.Type),
			Message: xe.Message,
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
