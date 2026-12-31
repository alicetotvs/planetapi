package planet

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

const (
	planetPathPrefix = "/api/v1/planets"
	testAPIKey       = "test-planetapi-shared-secret"
)

func TestNewRouterRequiresAPIKey(t *testing.T) {
	setProjectRoot(t)
	t.Setenv(apiKeyEnvVar, "")

	if _, err := NewRouter(context.Background(), NewHandler(nil)); err == nil {
		t.Fatal("expected router creation to fail without an API key")
	}
}

func TestRequestsRequireValidAPIKey(t *testing.T) {
	handler := setupRouter(t)
	for _, testCase := range []struct {
		name string
		keys []string
	}{
		{name: "missing"},
		{name: "incorrect", keys: []string{"incorrect-key"}},
		{name: "duplicate", keys: []string{testAPIKey, testAPIKey}},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, planetPathPrefix, nil)
			for _, key := range testCase.keys {
				req.Header.Add(apiKeyHeader, key)
			}
			rec := httptest.NewRecorder()

			handler.ServeHTTP(rec, req)

			if rec.Code != http.StatusUnauthorized {
				t.Fatalf("expected status %d, got %d: %s", http.StatusUnauthorized, rec.Code, rec.Body.String())
			}
			var response Error
			if err := json.NewDecoder(rec.Body).Decode(&response); err != nil {
				t.Fatalf("decode authentication response: %v", err)
			}
			if response.Code != authenticationErrorCode {
				t.Errorf("expected %s error code, got %q", authenticationErrorCode, response.Code)
			}
		})
	}
}

func TestRequestValidationReturnsErrorSchema(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, planetPathPrefix, strings.NewReader(
		`{"diameter":"not-an-integer","distanceFromSun":123}`,
	))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set(apiKeyHeader, testAPIKey)
	rec := httptest.NewRecorder()

	setupRouter(t).ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected status %d, got %d: %s", http.StatusBadRequest, rec.Code, rec.Body.String())
	}
	if got := rec.Header().Get("Content-Type"); got != "application/json" {
		t.Fatalf("expected application/json content type, got %q", got)
	}

	var response Error
	if err := json.NewDecoder(rec.Body).Decode(&response); err != nil {
		t.Fatalf("decode validation response: %v", err)
	}
	if response.Code != schemaErrorCode {
		t.Errorf("expected validation error code, got %q", response.Code)
	}
	if response.Message == "" {
		t.Error("expected a validation error message")
	}
}

func TestStrictRequestBindingReturnsErrorSchema(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, planetPathPrefix, strings.NewReader(`{"diameter":`))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set(apiKeyHeader, testAPIKey)
	rec := httptest.NewRecorder()

	setupRouter(t).ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected status %d, got %d: %s", http.StatusBadRequest, rec.Code, rec.Body.String())
	}
	if got := rec.Header().Get("Content-Type"); got != "application/json" {
		t.Fatalf("expected application/json content type, got %q", got)
	}

	var response Error
	if err := json.NewDecoder(rec.Body).Decode(&response); err != nil {
		t.Fatalf("decode strict request error: %v", err)
	}
	if response.Code != schemaErrorCode {
		t.Errorf("expected %s error code, got %q", schemaErrorCode, response.Code)
	}
	if response.Message == "" {
		t.Error("expected a strict request error message")
	}
}

func setupRouter(t *testing.T) http.Handler {
	t.Helper()
	setProjectRoot(t)
	t.Setenv(apiKeyEnvVar, testAPIKey)

	router, err := NewRouter(context.Background(), NewHandler(nil))
	if err != nil {
		t.Fatalf("create router: %v", err)
	}
	return router
}

func setProjectRoot(t *testing.T) {
	t.Helper()
	t.Chdir("../..")
}
