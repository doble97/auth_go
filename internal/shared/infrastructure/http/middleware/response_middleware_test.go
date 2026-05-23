package sharedmiddleware

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	sharedentities "github.com/doble97/auth_go/internal/shared/domain/entities"
	sharedresponses "github.com/doble97/auth_go/internal/shared/infrastructure/http/responses"
)

func TestResponseMiddleware_Success(t *testing.T) {
	handler := func(w http.ResponseWriter, r *http.Request) (any, error) {
		return map[string]string{"message": "ok"}, nil
	}

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	ResponseMiddleware(handler).ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", rec.Code)
	}
	if rec.Header().Get("Content-Type") != "application/json" {
		t.Fatalf("expected Content-Type application/json, got %q", rec.Header().Get("Content-Type"))
	}

	var resp sharedresponses.APIResponse
	if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil {
		t.Fatal(err)
	}
	if !resp.Success {
		t.Fatal("expected success true")
	}
	if resp.Error != "" {
		t.Fatalf("expected error empty, got %q", resp.Error)
	}
}

func TestResponseMiddleware_ErrorMapping(t *testing.T) {
	cases := []struct {
		name       string
		err        error
		wantStatus int
	}{
		{"create user", sharedentities.ErrCreateUser, http.StatusConflict},
		{"invalid credentials", sharedentities.ErrInvalidCredentials, http.StatusUnauthorized},
		{"invalid content", sharedentities.ErrInvalidContent, http.StatusBadRequest},
		{"internal server", sharedentities.ErrInternalServer, http.StatusInternalServerError},
		{"unknown", errUnknown{}, http.StatusInternalServerError},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			handler := func(w http.ResponseWriter, r *http.Request) (any, error) {
				return nil, tc.err
			}

			rec := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodGet, "/test", nil)
			ResponseMiddleware(handler).ServeHTTP(rec, req)

			if rec.Code != tc.wantStatus {
				t.Fatalf("expected status %d, got %d", tc.wantStatus, rec.Code)
			}

			var resp sharedresponses.APIResponse
			if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil {
				t.Fatal(err)
			}
			if resp.Success {
				t.Fatal("expected success false")
			}
			if resp.Error != tc.err.Error() {
				t.Fatalf("expected error %q, got %q", tc.err.Error(), resp.Error)
			}
		})
	}
}

type errUnknown struct{}

func (errUnknown) Error() string { return "unknown error" }
