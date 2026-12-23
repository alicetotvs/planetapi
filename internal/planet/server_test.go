package planet

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

const planetPathPrefix = "/api/v1/planets"
const testAPIKey = "test-planetapi-shared-secret"

func testOpenAPIFile(t *testing.T) string {
	t.Helper()

	_, sourceFile, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("unable to locate server_test.go")
	}

	return filepath.Join(filepath.Dir(sourceFile), "..", "..", "docs", "openapi.yaml")
}

func setupServer(t *testing.T) http.Handler {
	t.Helper()

	t.Setenv(apiKeyEnvVar, testAPIKey)
	server, err := NewServer(testOpenAPIFile(t))
	if err != nil {
		t.Fatalf("create server: %v", err)
	}
	return server.Handler
}

func TestNewServerRequiresAPIKey(t *testing.T) {
	t.Setenv(apiKeyEnvVar, "")

	if _, err := NewServer(testOpenAPIFile(t)); err == nil {
		t.Fatal("expected server creation to fail without an API key")
	}
}

func TestRequestsRequireValidAPIKey(t *testing.T) {
	handler := setupServer(t)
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

	setupServer(t).ServeHTTP(rec, req)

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

	setupServer(t).ServeHTTP(rec, req)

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

func TestPlanetHandlersSuccessfulRequest(t *testing.T) {
	const planetID = "018f4f3c-2a1b-7d98-8a4e-210000000001"
	cases := []struct {
		method string
		path   string
		status int
		body   string
	}{
		{http.MethodGet, planetPathPrefix, http.StatusOK, ""},
		{http.MethodPost, planetPathPrefix, http.StatusCreated, `{"diameter":12742000,"distanceFromSun":149600000000}`},
		{http.MethodGet, planetPathPrefix + "/" + planetID, http.StatusOK, ""},
		{http.MethodPut, planetPathPrefix + "/" + planetID, http.StatusOK, `{"diameter":12742000,"distanceFromSun":149600000000}`},
	}

	handler := setupServer(t)
	for _, testCase := range cases {
		t.Run(testCase.method+" "+testCase.path, func(t *testing.T) {
			req := httptest.NewRequest(testCase.method, testCase.path, strings.NewReader(testCase.body))
			req.Header.Set(apiKeyHeader, testAPIKey)
			if testCase.body != "" {
				req.Header.Set("Content-Type", "application/json")
			}
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, req)

			if rec.Code != testCase.status {
				t.Fatalf("expected status %d, got %d: %s", testCase.status, rec.Code, rec.Body.String())
			}
			if testCase.path == planetPathPrefix && testCase.method == http.MethodGet {
				var response PlanetList
				if err := json.NewDecoder(rec.Body).Decode(&response); err != nil {
					t.Fatalf("decode planet list: %v", err)
				}
				if len(response.Items) != 1 {
					t.Fatalf("expected the default planet in the list, got %+v", response.Items)
				}
				assertDefaultPlanet(t, response.Items[0])
				return
			}

			var response Planet
			if err := json.NewDecoder(rec.Body).Decode(&response); err != nil {
				t.Fatalf("decode planet: %v", err)
			}
			assertDefaultPlanet(t, response)
			if testCase.method == http.MethodPost && !strings.HasPrefix(rec.Header().Get("Location"), planetPathPrefix+"/") {
				t.Errorf("expected Location header for created planet, got %q", rec.Header().Get("Location"))
			}
		})
	}
}

func TestPlanetHandlersReturnNotFoundForConfiguredIDParam(t *testing.T) {
	handler := setupServer(t)
	for _, method := range []string{http.MethodGet, http.MethodPut, http.MethodDelete} {
		t.Run(method, func(t *testing.T) {
			body := ""
			if method == http.MethodPut {
				body = `{"diameter":12742000,"distanceFromSun":149600000000}`
			}
			req := httptest.NewRequest(method, planetPathPrefix+"/"+missingID, strings.NewReader(body))
			req.Header.Set(apiKeyHeader, testAPIKey)
			if body != "" {
				req.Header.Set("Content-Type", "application/json")
			}
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, req)

			if rec.Code != http.StatusNotFound {
				t.Fatalf("expected status %d, got %d: %s", http.StatusNotFound, rec.Code, rec.Body.String())
			}
			var response Error
			if err := json.NewDecoder(rec.Body).Decode(&response); err != nil {
				t.Fatalf("decode not-found response: %v", err)
			}
			if response.Code != notFoundErrorCode {
				t.Errorf("expected %s error code, got %q", notFoundErrorCode, response.Code)
			}
		})
	}
}

func assertDefaultPlanet(t *testing.T, got Planet) {
	t.Helper()
	if got.Diameter != 12_742_000 {
		t.Errorf("expected default diameter 12742000, got %d", got.Diameter)
	}
	if got.DistanceFromSun != 149_600_000_000 {
		t.Errorf("expected default distance from sun 149600000000, got %d", got.DistanceFromSun)
	}
	if got.Composition == nil || *got.Composition != PlanetCompositionRock {
		t.Errorf("expected default composition rock, got %v", got.Composition)
	}
	if got.AverageSurfaceTemperature == nil || *got.AverageSurfaceTemperature != 15 {
		t.Errorf("expected default average surface temperature 15, got %v", got.AverageSurfaceTemperature)
	}
}
