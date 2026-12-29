package httpapi

import (
	"errors"
	"haxball-kits/internal/domain"
	"haxball-kits/internal/repository"
	"haxball-kits/internal/security"
	"net/http"
)

func (h *ShirtHandler) DeleteShirt(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if !domain.IsCanonicalUUID(id) {
		w.Header().Set("Content-Type", "application/json")
		setResponse(w, http.StatusBadRequest, newApiError("invalid shirt id").toJSON())
		return
	}

	ownerToken := r.Header.Get("X-Owner-Token")
	if ownerToken == "" {
		w.Header().Set("Content-Type", "application/json")
		setResponse(w, http.StatusUnauthorized, newApiError("owner token is required").toJSON())
		return
	}

	shirt, err := h.repo.Get(id)
	if err != nil {
		writeRepositoryError(w, "get shirt for deletion", err)
		return
	}
	if !shirt.OwnedBy(security.HashOwnerToken(ownerToken)) {
		w.Header().Set("Content-Type", "application/json")
		setResponse(w, http.StatusForbidden, newApiError("owner token is invalid").toJSON())
		return
	}

	if err := h.repo.Delete(id); err != nil {
		writeRepositoryError(w, "delete shirt", err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func writeRepositoryError(w http.ResponseWriter, operation string, err error) {
	w.Header().Set("Content-Type", "application/json")
	if errors.Is(err, repository.ErrNotFound) {
		setResponse(w, http.StatusNotFound, newApiError("shirt not found").toJSON())
		return
	}
	logInternalError(operation, err)
	setResponse(w, http.StatusInternalServerError, newApiError("internal server error").toJSON())
}
