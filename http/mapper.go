package httpx

import "github.com/hamid08/xerr"

func Map(err error) Response {
	if err == nil {
		return Response{
			Success: true,
		}
	}

	if xe, ok := err.(*xerr.Error); ok {
		return Response{
			Success: false,
			Type:    string(xe.Type),
			Message: xe.Message,
		}
	}

	// fallback
	return Response{
		Success: false,
		Type:    "INTERNAL",
		Message: err.Error(),
	}
}
