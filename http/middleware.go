package httpx

import (
	"encoding/json"
	"net/http"
)

func Write(w http.ResponseWriter, err error, data any) {
	w.Header().Set("Content-Type", "application/json")

	if err != nil {
		w.WriteHeader(http.StatusBadRequest)

		json.NewEncoder(w).Encode(Map(err))
		return
	}

	json.NewEncoder(w).Encode(Response{
		Success: true,
		Message: "ok",
	})
}