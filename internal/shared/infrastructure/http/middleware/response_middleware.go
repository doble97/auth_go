package sharedmiddleware

import (
	"encoding/json"
	"errors"
	"net/http"

	sharedentities "github.com/doble97/auth_go/internal/shared/domain/entities"
	sharedresponses "github.com/doble97/auth_go/internal/shared/infrastructure/http/responses"
)

type ActionHandler[T any] func(w http.ResponseWriter, r *http.Request) (T, error)

func ResponseMiddleware[T any](handler ActionHandler[T]) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		data, err := handler(w, r)
		w.Header().Set("Content-Type", "application/json")
		if err != nil {
			w.WriteHeader(mapErrorToStatusCode(err))
			json.NewEncoder(w).Encode(sharedresponses.NewErrorResponse(err.Error()))
			return
		}
		json.NewEncoder(w).Encode(sharedresponses.NewSuccessResponse(data))
	})
}

func mapErrorToStatusCode(err error) int {
	switch {
	case errors.Is(err, sharedentities.ErrCreateUser):
		return http.StatusConflict
	case errors.Is(err, sharedentities.ErrInvalidCredentials):
		return http.StatusUnauthorized
	case errors.Is(err, sharedentities.ErrInvalidContent):
		return http.StatusBadRequest
	case errors.Is(err, sharedentities.ErrInternalServer):
		return http.StatusInternalServerError
	default:
		return http.StatusInternalServerError
	}
}
