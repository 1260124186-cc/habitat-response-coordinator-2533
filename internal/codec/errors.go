package codec

import (
	"errors"
	"example.com/habitat-response-coordinator/internal/model"
	"net/http"
)

type APIError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

func WriteError(w http.ResponseWriter, status int, code, message string) {
	WriteJSON(w, status, APIError{Code: code, Message: message})
}
func MapError(err error) (int, string, string) {
	switch {
	case errors.Is(err, model.ErrNotFound):
		return http.StatusNotFound, "not_found", err.Error()
	case errors.Is(err, model.ErrConflict):
		return http.StatusConflict, "conflict", err.Error()
	case errors.Is(err, model.ErrInvalidState):
		return http.StatusConflict, "invalid_state", err.Error()
	case errors.Is(err, model.ErrUnavailable):
		return http.StatusConflict, "unavailable", err.Error()
	default:
		return http.StatusBadRequest, "invalid_request", err.Error()
	}
}
