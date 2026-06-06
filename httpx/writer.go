package httpx

import (
	"encoding/json"
	"net/http"
)

func Write[T any](
	w http.ResponseWriter,
	data T,
	err error,
) {
	w.Header().Set(
		"Content-Type",
		"application/json",
	)

	if err != nil {

		status, apiErr := Map(err)

		w.WriteHeader(status)

		_ = json.NewEncoder(w).Encode(
			ApiResponse[T]{
				Success: false,
				Error:   apiErr,
			},
		)

		return
	}

	w.WriteHeader(http.StatusOK)

	_ = json.NewEncoder(w).Encode(
		ApiResponse[T]{
			Success: true,
			Data:    &data,
		},
	)
}

func OK[T any](
	w http.ResponseWriter,
	data T,
) {
	Write(w, data, nil)
}

func Fail(
	w http.ResponseWriter,
	err error,
) {
	Write[any](w, nil, err)
}
