package httpapi

import (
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
	shirt     domain.Shirt
	getErr    error
	deleteErr error
	getCalls  int
	delCalls  int
}

func (f *deleteShirtFakeRepository) List(int, int) ([]domain.Shirt, error) {
	return []domain.Shirt{}, nil
}

func (f *deleteShirtFakeRepository) Create(domain.Shirt) error { return nil }
func (f *deleteShirtFakeRepository) Total() (int, error)       { return 0, nil }

func (f *deleteShirtFakeRepository) Get(string) (domain.Shirt, error) {
	f.getCalls++
	if f.getErr != nil {
		return domain.Shirt{}, f.getErr
	}
	return f.shirt, nil
}

func (f *deleteShirtFakeRepository) Delete(string) error {
	f.delCalls++
	return f.deleteErr
}

func newDeleteShirtTestHandler(repo repository.ShirtRepository) http.Handler {
	handler := NewShirtHandler(repo, time.Now, func() string { return "unused" })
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
	repo := &deleteShirtFakeRepository{
		shirt: domain.Shirt{
			ID:             createShirtID,
			OwnerTokenHash: security.HashOwnerToken(deleteOwnerToken),
		},
	}
	response := httptest.NewRecorder()
	newDeleteShirtTestHandler(repo).ServeHTTP(response, deleteShirtRequest("/shirts/"+createShirtID, deleteOwnerToken))

	if response.Code != http.StatusNoContent {
		t.Fatalf("status = %d, want %d; body = %q", response.Code, http.StatusNoContent, response.Body.String())
	}
	if response.Body.Len() != 0 {
		t.Errorf("response body = %q, want empty", response.Body.String())
	}
	if repo.getCalls != 1 || repo.delCalls != 1 {
		t.Errorf("Get/Delete calls = %d/%d, want 1/1", repo.getCalls, repo.delCalls)
	}
}

func TestDeleteShirt_RejectsInvalidID(t *testing.T) {
	repo := &deleteShirtFakeRepository{}
	response := httptest.NewRecorder()
	newDeleteShirtTestHandler(repo).ServeHTTP(response, deleteShirtRequest("/shirts/not-a-uuid", deleteOwnerToken))

	assertErrorResponse(t, response, http.StatusBadRequest)
	if repo.getCalls != 0 || repo.delCalls != 0 {
		t.Errorf("Get/Delete calls = %d/%d, want 0/0", repo.getCalls, repo.delCalls)
	}
}

func TestDeleteShirt_RequiresOwnerToken(t *testing.T) {
	repo := &deleteShirtFakeRepository{}
	response := httptest.NewRecorder()
	newDeleteShirtTestHandler(repo).ServeHTTP(response, deleteShirtRequest("/shirts/"+createShirtID, ""))

	assertErrorResponse(t, response, http.StatusUnauthorized)
	if repo.getCalls != 0 || repo.delCalls != 0 {
		t.Errorf("Get/Delete calls = %d/%d, want 0/0", repo.getCalls, repo.delCalls)
	}
}

func TestDeleteShirt_RejectsWrongOwnerToken(t *testing.T) {
	repo := &deleteShirtFakeRepository{
		shirt: domain.Shirt{
			ID:             createShirtID,
			OwnerTokenHash: security.HashOwnerToken(deleteOwnerToken),
		},
	}
	response := httptest.NewRecorder()
	newDeleteShirtTestHandler(repo).ServeHTTP(response, deleteShirtRequest("/shirts/"+createShirtID, "wrong-token"))

	assertErrorResponse(t, response, http.StatusForbidden)
	if repo.delCalls != 0 {
		t.Errorf("Delete() calls = %d, want 0", repo.delCalls)
	}
}

func TestDeleteShirt_ReturnsNotFound(t *testing.T) {
	repo := &deleteShirtFakeRepository{getErr: repository.ErrNotFound}
	response := httptest.NewRecorder()
	newDeleteShirtTestHandler(repo).ServeHTTP(response, deleteShirtRequest("/shirts/"+createShirtID, deleteOwnerToken))

	assertErrorResponse(t, response, http.StatusNotFound)
	if repo.delCalls != 0 {
		t.Errorf("Delete() calls = %d, want 0", repo.delCalls)
	}
}

func TestDeleteShirt_HidesRepositoryErrors(t *testing.T) {
	const internalMessage = "database connection details"
	repo := &deleteShirtFakeRepository{getErr: errors.New(internalMessage)}
	response := httptest.NewRecorder()
	newDeleteShirtTestHandler(repo).ServeHTTP(response, deleteShirtRequest("/shirts/"+createShirtID, deleteOwnerToken))

	body := response.Body.String()
	assertErrorResponse(t, response, http.StatusInternalServerError)
	if strings.Contains(body, internalMessage) {
		t.Errorf("response exposes internal error: %q", body)
	}
}

func TestDeleteShirt_ReturnsNotFoundIfDeletedBeforeDelete(t *testing.T) {
	repo := &deleteShirtFakeRepository{
		shirt:     domain.Shirt{ID: createShirtID, OwnerTokenHash: security.HashOwnerToken(deleteOwnerToken)},
		deleteErr: repository.ErrNotFound,
	}
	response := httptest.NewRecorder()
	newDeleteShirtTestHandler(repo).ServeHTTP(response, deleteShirtRequest("/shirts/"+createShirtID, deleteOwnerToken))

	assertErrorResponse(t, response, http.StatusNotFound)
}
