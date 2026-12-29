package httpapi

import (
	"context"
	"errors"
	"haxball-kits/internal/domain"
	"haxball-kits/internal/repository"
	"haxball-kits/internal/security"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

const deleteOwnerToken = "owner-token-for-delete"

type deleteShirtFakeRepository struct {
	deleteErr   error
	deleteCalls int
	gotID       string
	gotHash     string
	deleteCtx   context.Context
}

func (f *deleteShirtFakeRepository) List(context.Context, int, int) ([]domain.Shirt, error) {
	return []domain.Shirt{}, nil
}

func (f *deleteShirtFakeRepository) Create(context.Context, domain.Shirt) error { return nil }
func (f *deleteShirtFakeRepository) Total(context.Context) (int, error)         { return 0, nil }

func (f *deleteShirtFakeRepository) Get(context.Context, string) (domain.Shirt, error) {
	return domain.Shirt{}, repository.ErrNotFound
}

func (f *deleteShirtFakeRepository) DeleteOwned(ctx context.Context, id, ownerTokenHash string) error {
	f.deleteCalls++
	f.gotID = id
	f.gotHash = ownerTokenHash
	f.deleteCtx = ctx
	return f.deleteErr
}

func newDeleteShirtTestHandler(repo repository.ShirtRepository) http.Handler {
	handler := NewShirtHandler(repo, time.Now, func() string { return "unused" }, 0)
	return NewRouter(handler)
}

func deleteShirtRequest(path string, token string) *http.Request {
	request := httptest.NewRequest(http.MethodDelete, path, nil)
	if token != "" {
		request.Header.Set("X-Owner-Token", token)
	}
	return request
}

func TestDeleteShirt_DeletesWithOwnerToken(t *testing.T) {
	repo := &deleteShirtFakeRepository{}
	response := httptest.NewRecorder()
	newDeleteShirtTestHandler(repo).ServeHTTP(response, deleteShirtRequest("/shirts/"+createShirtID, deleteOwnerToken))

	if response.Code != http.StatusNoContent {
		t.Fatalf("status = %d, want %d; body = %q", response.Code, http.StatusNoContent, response.Body.String())
	}
	if response.Body.Len() != 0 {
		t.Errorf("response body = %q, want empty", response.Body.String())
	}
	if repo.deleteCalls != 1 {
		t.Errorf("DeleteOwned calls = %d, want 1", repo.deleteCalls)
	}
	if repo.gotID != createShirtID {
		t.Errorf("DeleteOwned id = %q, want %q", repo.gotID, createShirtID)
	}
	if repo.gotHash != security.HashOwnerToken(deleteOwnerToken) {
		t.Errorf("DeleteOwned hash = %q, want hash of owner token", repo.gotHash)
	}
}

func TestDeleteShirt_RejectsInvalidID(t *testing.T) {
	repo := &deleteShirtFakeRepository{}
	response := httptest.NewRecorder()
	newDeleteShirtTestHandler(repo).ServeHTTP(response, deleteShirtRequest("/shirts/not-a-uuid", deleteOwnerToken))

	assertErrorResponse(t, response, http.StatusBadRequest)
	if repo.deleteCalls != 0 {
		t.Errorf("DeleteOwned calls = %d, want 0", repo.deleteCalls)
	}
}

func TestDeleteShirt_RequiresOwnerToken(t *testing.T) {
	repo := &deleteShirtFakeRepository{}
	response := httptest.NewRecorder()
	newDeleteShirtTestHandler(repo).ServeHTTP(response, deleteShirtRequest("/shirts/"+createShirtID, ""))

	assertErrorResponse(t, response, http.StatusUnauthorized)
	if repo.deleteCalls != 0 {
		t.Errorf("DeleteOwned calls = %d, want 0", repo.deleteCalls)
	}
}

func TestDeleteShirt_RejectsWrongOwnerToken(t *testing.T) {
	repo := &deleteShirtFakeRepository{deleteErr: repository.ErrNotOwner}
	response := httptest.NewRecorder()
	newDeleteShirtTestHandler(repo).ServeHTTP(response, deleteShirtRequest("/shirts/"+createShirtID, "wrong-token"))

	assertErrorResponse(t, response, http.StatusForbidden)
	if repo.deleteCalls != 1 {
		t.Errorf("DeleteOwned calls = %d, want 1", repo.deleteCalls)
	}
	if repo.gotHash != security.HashOwnerToken("wrong-token") {
		t.Errorf("DeleteOwned hash = %q, want hash of wrong token", repo.gotHash)
	}
}

func TestDeleteShirt_ReturnsNotFound(t *testing.T) {
	repo := &deleteShirtFakeRepository{deleteErr: repository.ErrNotFound}
	response := httptest.NewRecorder()
	newDeleteShirtTestHandler(repo).ServeHTTP(response, deleteShirtRequest("/shirts/"+createShirtID, deleteOwnerToken))

	assertErrorResponse(t, response, http.StatusNotFound)
}

func TestDeleteShirt_HidesRepositoryErrors(t *testing.T) {
	const internalMessage = "database connection details"
	repo := &deleteShirtFakeRepository{deleteErr: errors.New(internalMessage)}
	response := httptest.NewRecorder()
	newDeleteShirtTestHandler(repo).ServeHTTP(response, deleteShirtRequest("/shirts/"+createShirtID, deleteOwnerToken))

	body := response.Body.String()
	assertErrorResponse(t, response, http.StatusInternalServerError)
	if strings.Contains(body, internalMessage) {
		t.Errorf("response exposes internal error: %q", body)
	}
}

func TestDeleteShirt_PassesRequestContextToRepository(t *testing.T) {
	repo := &deleteShirtFakeRepository{}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	request := deleteShirtRequest("/shirts/"+createShirtID, deleteOwnerToken).WithContext(ctx)
	response := httptest.NewRecorder()

	newDeleteShirtTestHandler(repo).ServeHTTP(response, request)

	if response.Code != http.StatusNoContent {
		t.Fatalf("status = %d, want %d; body = %q", response.Code, http.StatusNoContent, response.Body.String())
	}
	if repo.deleteCtx.Err() != context.Canceled {
		t.Errorf("repository context error = %v, want context.Canceled", repo.deleteCtx.Err())
	}
}
