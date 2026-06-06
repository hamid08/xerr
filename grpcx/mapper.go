package grpcx

import (
	"errors"

	"github.com/hamid08/xerr"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func Map(err error) error {
	if err == nil {
		return nil
	}

	var xe *xerr.Error

	if errors.As(err, &xe) {
		return status.Error(
			toGRPCCode(xe.Type),
			xe.Message,
		)
	}

	return status.Error(
		codes.Internal,
		err.Error(),
	)
}

func toGRPCCode(
	t xerr.ErrorType,
) codes.Code {

	switch t {

	case xerr.NotFound:
		return codes.NotFound

	case xerr.Validation:
		return codes.InvalidArgument

	case xerr.Unauthorized:
		return codes.Unauthenticated

	case xerr.Forbidden:
		return codes.PermissionDenied

	case xerr.Conflict:
		return codes.AlreadyExists

	default:
		return codes.Internal
	}
}
