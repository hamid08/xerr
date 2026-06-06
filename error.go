package xerr

type Error struct {
	Type    ErrorType
	Code    string
	Message string
	Err     error
	Meta    map[string]any
	Stack   []uintptr
}

func (e *Error) Error() string {
	return string(e.Type) + ": " + e.Message
}

func (e *Error) Unwrap() error {
	return e.Err
}

func (e *Error) WithMeta(key string, value any) *Error {
	if e.Meta == nil {
		e.Meta = make(map[string]any)
	}
	e.Meta[key] = value
	return e
}
