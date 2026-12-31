package planet

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"
)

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

	handler := setupHandler(t)
	for _, testCase := range cases {
		t.Run(testCase.method+" "+testCase.path, func(t *testing.T) {
			req := httptest.NewRequest(testCase.method, testCase.path, strings.NewReader(testCase.body))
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
	handler := setupHandler(t)
	for _, method := range []string{http.MethodGet, http.MethodPut, http.MethodDelete} {
		t.Run(method, func(t *testing.T) {
			body := ""
			if method == http.MethodPut {
				body = `{"diameter":12742000,"distanceFromSun":149600000000}`
			}
			req := httptest.NewRequest(method, planetPathPrefix+"/"+missingID, strings.NewReader(body))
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

func setupHandler(t *testing.T) http.Handler {
	t.Helper()
	router := chi.NewRouter()
	registerRoutes(router, NewHandler(nil))
	return router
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
