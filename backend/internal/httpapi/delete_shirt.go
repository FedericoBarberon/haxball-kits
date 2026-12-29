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

	if err := h.repo.DeleteOwned(r.Context(), id, security.HashOwnerToken(ownerToken)); err != nil {
		if errors.Is(err, repository.ErrNotOwner) {
			w.Header().Set("Content-Type", "application/json")
			setResponse(w, http.StatusForbidden, newApiError("owner token is invalid").toJSON())
			return
		}
		writeRepositoryError(w, "delete shirt", err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
