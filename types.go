package xerr

type ErrorType string

const (
	Validation   ErrorType = "VALIDATION"
	Unauthorized ErrorType = "UNAUTHORIZED"
	Forbidden    ErrorType = "FORBIDDEN"
	NotFound     ErrorType = "NOT_FOUND"
	Conflict     ErrorType = "CONFLICT"
	Internal     ErrorType = "INTERNAL"
)
