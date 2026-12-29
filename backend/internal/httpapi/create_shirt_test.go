package httpapi

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"haxball-kits/internal/domain"
	"haxball-kits/internal/repository"
	"haxball-kits/internal/security"
)

const (
	createShirtID    = "550e8400-e29b-41d4-a716-446655440000"
	createOwnerToken = "660e8400-e29b-41d4-a716-446655440000"
)

type createShirtFakeRepository struct {
	created    domain.Shirt
	createErr  error
	createCall int
}

func (f *createShirtFakeRepository) List(int, int) ([]domain.Shirt, error) {
	return []domain.Shirt{}, nil
}

func (f *createShirtFakeRepository) Create(shirt domain.Shirt) error {
	f.createCall++
	f.created = shirt
	return f.createErr
}

func (f *createShirtFakeRepository) Total() (int, error) {
	return 0, nil
}

func (f *createShirtFakeRepository) Get(string) (domain.Shirt, error) {
	return domain.Shirt{}, repository.ErrNotFound
}

func (f *createShirtFakeRepository) Delete(string) error {
	return repository.ErrNotFound
}

func newCreateShirtHandler(repo repository.ShirtRepository) *ShirtHandler {
	return NewShirtHandler(
		repo,
		func() time.Time {
			return time.Date(2026, time.January, 2, 3, 4, 5, 0, time.UTC)
		},
		func() string {
			return createOwnerToken
		},
	)
}

func validCreateShirtJSON() string {
	return `{
		"id": "550e8400-e29b-41d4-a716-446655440000",
		"name": "Classic",
		"angle": 180,
		"textColor": "#ABCDEF",
		"colors": ["#123456", "#FEDCBA"]
	}`
}

func TestCreateShirt_CreatesAndReturnsOwnerToken(t *testing.T) {
	repo := &createShirtFakeRepository{}
	handler := newCreateShirtHandler(repo)
	request := httptest.NewRequest(http.MethodPost, "/shirts", strings.NewReader(validCreateShirtJSON()))
	request.Header.Set("Content-Type", "application/json")
	response := httptest.NewRecorder()

	handler.CreateShirt(response, request)

	if response.Code != http.StatusCreated {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusCreated)
	}
	assertJSONContentType(t, response)

	var body struct {
		OwnerToken string `json:"ownerToken"`
	}
	decodeJSON(t, response, &body)
	if body.OwnerToken != createOwnerToken {
		t.Errorf("ownerToken = %q, want %q", body.OwnerToken, createOwnerToken)
	}
	if repo.createCall != 1 {
		t.Fatalf("Create() calls = %d, want 1", repo.createCall)
	}
	if repo.created.Name != "Classic" {
		t.Errorf("created Name = %q, want %q", repo.created.Name, "Classic")
	}
	if repo.created.CreatedAt.IsZero() {
		t.Fatal("created CreatedAt is zero")
	}
	if !repo.created.CreatedAt.Equal(time.Date(2026, time.January, 2, 3, 4, 5, 0, time.UTC)) {
		t.Errorf("created CreatedAt = %v, want injected time", repo.created.CreatedAt)
	}
	if repo.created.TextColor != "#abcdef" {
		t.Errorf("created TextColor = %q, want %q", repo.created.TextColor, "#abcdef")
	}
	if !equalStrings(repo.created.Colors, []string{"#123456", "#fedcba"}) {
		t.Errorf("created Colors = %#v, want %#v", repo.created.Colors, []string{"#123456", "#fedcba"})
	}
	if repo.created.OwnerTokenHash == createOwnerToken {
		t.Fatal("created shirt stores owner token in clear")
	}
	if !repo.created.OwnedBy(security.HashOwnerToken(createOwnerToken)) {
		t.Fatal("created shirt does not accept the hash of the returned owner token")
	}
}

func TestCreateShirt_RejectsInvalidJSON(t *testing.T) {
	tests := []struct {
		name string
		body string
	}{
		{name: "empty body", body: ""},
		{name: "malformed JSON", body: `{"id":`},
		{name: "wrong field type", body: `{"id": 123}`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &createShirtFakeRepository{}
			handler := newCreateShirtHandler(repo)
			request := httptest.NewRequest(http.MethodPost, "/shirts", strings.NewReader(tt.body))
			response := httptest.NewRecorder()

			handler.CreateShirt(response, request)

			assertErrorResponse(t, response, http.StatusBadRequest)
			if repo.createCall != 0 {
				t.Errorf("Create() calls = %d, want 0", repo.createCall)
			}
		})
	}
}

func TestCreateShirt_RejectsForbiddenFields(t *testing.T) {
	tests := []struct {
		name  string
		field string
		value string
	}{
		{name: "createdAt", field: "createdAt", value: `"2026-01-02T03:04:05Z"`},
		{name: "ownerToken", field: "ownerToken", value: `"secret"`},
		{name: "ownerTokenHash", field: "ownerTokenHash", value: `"secret-hash"`},
		{name: "unknown field", field: "unexpected", value: `"value"`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var payload map[string]json.RawMessage
			if err := json.Unmarshal([]byte(validCreateShirtJSON()), &payload); err != nil {
				t.Fatalf("decode fixture: %v", err)
			}
			payload[tt.field] = json.RawMessage(tt.value)
			body, err := json.Marshal(payload)
			if err != nil {
				t.Fatalf("encode fixture: %v", err)
			}

			repo := &createShirtFakeRepository{}
			handler := newCreateShirtHandler(repo)
			request := httptest.NewRequest(http.MethodPost, "/shirts", bytes.NewReader(body))
			response := httptest.NewRecorder()

			handler.CreateShirt(response, request)

			assertErrorResponse(t, response, http.StatusBadRequest)
			if repo.createCall != 0 {
				t.Errorf("Create() calls = %d, want 0", repo.createCall)
			}
		})
	}
}

func TestCreateShirt_RejectsNameWithSurroundingWhitespace(t *testing.T) {
	for _, name := range []string{" Classic", "Classic ", "  "} {
		t.Run(name, func(t *testing.T) {
			body := strings.Replace(validCreateShirtJSON(), `"Classic"`, `"`+name+`"`, 1)
			repo := &createShirtFakeRepository{}
			handler := newCreateShirtHandler(repo)
			request := httptest.NewRequest(http.MethodPost, "/shirts", strings.NewReader(body))
			response := httptest.NewRecorder()

			handler.CreateShirt(response, request)

			assertErrorResponse(t, response, http.StatusBadRequest)
			if repo.createCall != 0 {
				t.Errorf("Create() calls = %d, want 0", repo.createCall)
			}
		})
	}
}

func TestCreateShirt_RejectsBodyLargerThan2KiB(t *testing.T) {
	body := validCreateShirtJSON() + strings.Repeat(" ", maxBodyLength)
	repo := &createShirtFakeRepository{}
	handler := newCreateShirtHandler(repo)
	request := httptest.NewRequest(http.MethodPost, "/shirts", strings.NewReader(body))
	response := httptest.NewRecorder()

	handler.CreateShirt(response, request)

	assertErrorResponse(t, response, http.StatusRequestEntityTooLarge)
	if repo.createCall != 0 {
		t.Errorf("Create() calls = %d, want 0", repo.createCall)
	}
}

func TestCreateShirt_AllowsBodyAt2KiB(t *testing.T) {
	body := validCreateShirtJSON()
	body += strings.Repeat(" ", maxBodyLength-len(body))
	repo := &createShirtFakeRepository{}
	handler := newCreateShirtHandler(repo)
	request := httptest.NewRequest(http.MethodPost, "/shirts", strings.NewReader(body))
	response := httptest.NewRecorder()

	handler.CreateShirt(response, request)

	if response.Code != http.StatusCreated {
		t.Fatalf("status = %d, want %d; body = %q", response.Code, http.StatusCreated, response.Body.String())
	}
}

func TestCreateShirt_LimitsAttemptsPerIP(t *testing.T) {
	repo := &createShirtFakeRepository{}
	handler := newCreateShirtHandler(repo)

	for attempt := 1; attempt <= publishRequestLimit; attempt++ {
		request := httptest.NewRequest(http.MethodPost, "/shirts", strings.NewReader(validCreateShirtJSON()))
		request.RemoteAddr = "192.0.2.10:12345"
		response := httptest.NewRecorder()
		handler.CreateShirt(response, request)
		if response.Code != http.StatusCreated {
			t.Fatalf("attempt %d status = %d, want %d", attempt, response.Code, http.StatusCreated)
		}
	}

	request := httptest.NewRequest(http.MethodPost, "/shirts", strings.NewReader(validCreateShirtJSON()))
	request.RemoteAddr = "192.0.2.10:54321"
	response := httptest.NewRecorder()
	handler.CreateShirt(response, request)

	assertErrorResponse(t, response, http.StatusTooManyRequests)
	if got := response.Header().Get("Retry-After"); got != "3600" {
		t.Errorf("Retry-After = %q, want %q", got, "3600")
	}
}

func TestCreateShirt_RateLimitIsPerIP(t *testing.T) {
	handler := newCreateShirtHandler(&createShirtFakeRepository{})
	for attempt := 0; attempt < publishRequestLimit; attempt++ {
		request := httptest.NewRequest(http.MethodPost, "/shirts", strings.NewReader(validCreateShirtJSON()))
		request.RemoteAddr = "192.0.2.10:12345"
		response := httptest.NewRecorder()
		handler.CreateShirt(response, request)
	}

	request := httptest.NewRequest(http.MethodPost, "/shirts", strings.NewReader(validCreateShirtJSON()))
	request.RemoteAddr = "192.0.2.11:12345"
	response := httptest.NewRecorder()
	handler.CreateShirt(response, request)
	if response.Code != http.StatusCreated {
		t.Fatalf("second IP status = %d, want %d", response.Code, http.StatusCreated)
	}
}

func TestCreateShirt_ValidationErrorReturnsBadRequest(t *testing.T) {
	tests := []struct {
		name  string
		field string
		value string
	}{
		{name: "invalid id", field: "id", value: `"not-a-uuid"`},
		{name: "empty name", field: "name", value: `""`},
		{name: "invalid angle", field: "angle", value: `360`},
		{name: "invalid text color", field: "textColor", value: `"#12345"`},
		{name: "invalid colors count", field: "colors", value: `[]`},
		{name: "invalid color value", field: "colors", value: `["#123456", "#GGGGGG"]`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var payload map[string]json.RawMessage
			if err := json.Unmarshal([]byte(validCreateShirtJSON()), &payload); err != nil {
				t.Fatalf("decode fixture: %v", err)
			}
			payload[tt.field] = json.RawMessage(tt.value)
			body, err := json.Marshal(payload)
			if err != nil {
				t.Fatalf("encode fixture: %v", err)
			}

			repo := &createShirtFakeRepository{}
			handler := newCreateShirtHandler(repo)
			request := httptest.NewRequest(http.MethodPost, "/shirts", bytes.NewReader(body))
			response := httptest.NewRecorder()

			handler.CreateShirt(response, request)

			assertErrorResponse(t, response, http.StatusBadRequest)
			if repo.createCall != 0 {
				t.Errorf("Create() calls = %d, want 0", repo.createCall)
			}
		})
	}
}

func TestCreateShirt_AlreadyExistingIDReturnsConflict(t *testing.T) {
	const internalMessage = "duplicate ID details"
	repo := &createShirtFakeRepository{createErr: errors.Join(repository.ErrAlreadyExists, errors.New(internalMessage))}
	handler := newCreateShirtHandler(repo)
	request := httptest.NewRequest(http.MethodPost, "/shirts", strings.NewReader(validCreateShirtJSON()))
	response := httptest.NewRecorder()

	handler.CreateShirt(response, request)

	assertErrorResponse(t, response, http.StatusConflict)
	if strings.Contains(response.Body.String(), internalMessage) {
		t.Fatalf("response exposes internal error: %q", response.Body.String())
	}
}

func TestCreateShirt_UnknownRepositoryErrorReturnsInternalServerError(t *testing.T) {
	const internalMessage = "database connection details"
	repo := &createShirtFakeRepository{createErr: errors.New(internalMessage)}
	handler := newCreateShirtHandler(repo)
	request := httptest.NewRequest(http.MethodPost, "/shirts", strings.NewReader(validCreateShirtJSON()))
	response := httptest.NewRecorder()

	handler.CreateShirt(response, request)

	assertErrorResponse(t, response, http.StatusInternalServerError)
	if strings.Contains(response.Body.String(), internalMessage) {
		t.Fatalf("response exposes internal error: %q", response.Body.String())
	}
}

func assertErrorResponse(t *testing.T, response *httptest.ResponseRecorder, wantStatus int) {
	t.Helper()
	if response.Code != wantStatus {
		t.Fatalf("status = %d, want %d; body = %q", response.Code, wantStatus, response.Body.String())
	}
	assertJSONContentType(t, response)

	var body struct {
		Error string `json:"error"`
	}
	decodeJSON(t, response, &body)
	if body.Error == "" {
		t.Error("error response has an empty error field")
	}
}

func equalStrings(got, want []string) bool {
	if len(got) != len(want) {
		return false
	}
	for i := range want {
		if got[i] != want[i] {
			return false
		}
	}
	return true
}
