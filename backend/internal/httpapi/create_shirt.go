package httpapi

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"haxball-kits/internal/domain"
	"haxball-kits/internal/repository"
	"haxball-kits/internal/security"
	"io"
	"mime"
	"net/http"
	"strconv"
	"time"
)

const maxBodyLength = 2 * 1024

type RequestShirt struct {
	ID        string   `json:"id"`
	Name      string   `json:"name"`
	Angle     int      `json:"angle"`
	TextColor string   `json:"textColor"`
	Colors    []string `json:"colors"`
}

type TokenResponse struct {
	OwnerToken string `json:"ownerToken"`
}

func newTokenResponse(token string) TokenResponse {
	return TokenResponse{token}
}

func (r TokenResponse) toJSON() []byte {
	jsonBytes, _ := json.Marshal(r)
	return jsonBytes
}

func (h *ShirtHandler) CreateShirt(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	mediaType, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || mediaType != "application/json" {
		setResponse(w, http.StatusUnsupportedMediaType, newApiError("Content-Type must be application/json").toJSON())
		return
	}

	allowed, retryAfter := h.publishRateLimiter.allow(clientIPFromRequest(r, h.trustedProxyHops))
	if !allowed {
		retryAfterSeconds := (retryAfter + time.Second - 1) / time.Second
		w.Header().Set("Retry-After", strconv.FormatInt(int64(retryAfterSeconds), 10))
		setResponse(w, http.StatusTooManyRequests, newApiError("publication rate limit exceeded").toJSON())
		return
	}

	bodyLimitedReader := http.MaxBytesReader(w, r.Body, maxBodyLength)
	body, err := io.ReadAll(bodyLimitedReader)
	if err != nil {
		var maxBytesErr *http.MaxBytesError
		if errors.As(err, &maxBytesErr) {
			setResponse(w, http.StatusRequestEntityTooLarge, newApiError("shirt payload exceeds 2 KiB").toJSON())
		} else {
			setResponse(w, http.StatusBadRequest, newApiError("invalid shirt payload").toJSON())
		}
		return
	}

	var reqShirt RequestShirt
	decoder := json.NewDecoder(bytes.NewReader(body))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&reqShirt); err != nil {
		setResponse(w, http.StatusBadRequest, newApiError("invalid shirt payload").toJSON())
		return
	}
	if err := decoder.Decode(&struct{}{}); err != io.EOF {
		setResponse(w, http.StatusBadRequest, newApiError("invalid shirt payload").toJSON())
		return
	}

	shirtInput := domain.NewShirtInput{
		ID:        reqShirt.ID,
		Name:      reqShirt.Name,
		Angle:     reqShirt.Angle,
		TextColor: reqShirt.TextColor,
		Colors:    reqShirt.Colors,
	}

	plainToken := h.newToken()
	hashedToken := security.HashOwnerToken(plainToken)
	shirt, err := domain.NewShirt(shirtInput, h.now(), hashedToken)
	if err != nil {
		if validationErr, ok := errors.AsType[*domain.ValidationError](err); ok {
			setResponse(w, http.StatusBadRequest, newApiError(fmt.Sprintf("invalid field \"%s\": %s", validationErr.Field, validationErr.Message)).toJSON())
		} else {
			logInternalError("validate created shirt", err)
			setResponse(w, http.StatusInternalServerError, newApiError("internal server error").toJSON())
		}
		return
	}

	err = h.repo.Create(r.Context(), shirt)
	if err != nil {
		if errors.Is(err, repository.ErrAlreadyExists) {
			setResponse(w, http.StatusConflict, newApiError("id already exists").toJSON())
		} else if errors.Is(err, repository.ErrCapacityExceeded) {
			setResponse(w, http.StatusInsufficientStorage, newApiError("community shirt capacity limit reached").toJSON())
		} else {
			logInternalError("create shirt", err)
			setResponse(w, http.StatusInternalServerError, newApiError("internal server error").toJSON())
		}
		return
	}

	setResponse(w, http.StatusCreated, newTokenResponse(plainToken).toJSON())
}
