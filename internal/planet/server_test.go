package planet

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/getkin/kin-openapi/openapi3"
)

func TestRequestValidationReturnsErrorSchema(t *testing.T) {
	swagger, err := openapi3.NewLoader().LoadFromFile("../../docs/openapi.yaml")
	if err != nil {
		t.Fatal(err)
	}

	req := httptest.NewRequest(http.MethodPost, "/api/v1/planets", strings.NewReader(
		`{"diameter":"not-an-integer","distanceFromSun":123}`,
	))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	newRouter(swagger).ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected status %d, got %d: %s", http.StatusBadRequest, rec.Code, rec.Body.String())
	}
	if got := rec.Header().Get("Content-Type"); got != "application/json" {
		t.Fatalf("expected application/json content type, got %q", got)
	}

	var response Error
	if err = json.NewDecoder(rec.Body).Decode(&response); err != nil {
		t.Fatalf("decode validation response: %v", err)
	}
	if response.Code != "SCHEMA_ERROR" {
		t.Errorf("expected validation error code, got %q", response.Code)
	}
	if response.Message == "" {
		t.Error("expected a validation error message")
	}
}

func TestPlanetHandlersSuccessfulRequest(t *testing.T) {
	const planetID = "018f4f3c-2a1b-7d98-8a4e-210000000001"
	cases := []struct {
		method string
		path   string
		status int
	}{
		{http.MethodGet, "/api/v1/planets", http.StatusOK},
		{http.MethodPost, "/api/v1/planets", http.StatusCreated},
		{http.MethodGet, "/api/v1/planets/" + planetID, http.StatusOK},
		{http.MethodPut, "/api/v1/planets/" + planetID, http.StatusOK},
	}

	router := newRouter(nil)
	for _, testCase := range cases {
		t.Run(testCase.method+" "+testCase.path, func(t *testing.T) {
			req := httptest.NewRequest(testCase.method, testCase.path, nil)
			rec := httptest.NewRecorder()
			router.ServeHTTP(rec, req)

			if rec.Code != testCase.status {
				t.Fatalf("expected status %d, got %d: %s", testCase.status, rec.Code, rec.Body.String())
			}
			if testCase.path == "/api/v1/planets" && testCase.method == http.MethodGet {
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
			if testCase.method == http.MethodPost && !strings.HasPrefix(rec.Header().Get("Location"), "/api/v1/planets/") {
				t.Errorf("expected Location header for created planet, got %q", rec.Header().Get("Location"))
			}
		})
	}
}

func TestPlanetHandlersReturnNotFoundForConfiguredIDParam(t *testing.T) {
	const missingID = "f8f4A0BB-C1Ae-7D98-baAC-bf1AEb4eabB6"
	router := newRouter(nil)
	for _, method := range []string{http.MethodGet, http.MethodPut, http.MethodDelete} {
		t.Run(method, func(t *testing.T) {
			req := httptest.NewRequest(method, "/api/v1/planets/"+missingID, nil)
			rec := httptest.NewRecorder()
			router.ServeHTTP(rec, req)

			if rec.Code != http.StatusNotFound {
				t.Fatalf("expected status %d, got %d: %s", http.StatusNotFound, rec.Code, rec.Body.String())
			}
			var response Error
			if err := json.NewDecoder(rec.Body).Decode(&response); err != nil {
				t.Fatalf("decode not-found response: %v", err)
			}
			if response.Code != "NOT_FOUND" {
				t.Errorf("expected NOT_FOUND error code, got %q", response.Code)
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
