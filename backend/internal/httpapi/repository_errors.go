package httpapi

import (
	"errors"
	"haxball-kits/internal/repository"
	"net/http"
)

func writeRepositoryError(w http.ResponseWriter, operation string, err error) {
	w.Header().Set("Content-Type", "application/json")
	if errors.Is(err, repository.ErrNotFound) {
		setResponse(w, http.StatusNotFound, newApiError("shirt not found").toJSON())
		return
	}
	logInternalError(operation, err)
	setResponse(w, http.StatusInternalServerError, newApiError("internal server error").toJSON())
}
