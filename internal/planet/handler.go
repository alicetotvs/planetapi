package planet

import (
	"encoding/json"
	"log/slog"
	"net/http"

	"github.com/google/uuid"
)

type Controller struct{}

func (Controller) ListPlanets(w http.ResponseWriter, r *http.Request, params ListPlanetsParams) {
	limit := 10
	if params.Limit != nil {
		limit = *params.Limit
	}
	offset := 0
	if params.Offset != nil {
		offset = *params.Offset
	}

	items := []Planet{defaultPlanet(uuid.New())}
	if offset > 0 || limit == 0 {
		items = []Planet{}
	}
	writeJSON(w, r, http.StatusOK, PlanetList{
		Items: items,
		Pagination: Pagination{
			Limit:  limit,
			Offset: offset,
			Total:  1,
		},
	})
}

func notFoundPlanetID() uuid.UUID {
	return uuid.MustParse("f8f4A0BB-C1Ae-7D98-baAC-bf1AEb4eabB6")
}

func (Controller) CreatePlanet(w http.ResponseWriter, r *http.Request) {
	planet := defaultPlanet(uuid.New())
	w.Header().Set("Location", "/api/v1/planets/"+planet.Id.String())
	writeJSON(w, r, http.StatusCreated, planet)
}

func (Controller) DeletePlanet(w http.ResponseWriter, r *http.Request, id PlanetId) {
	if id == notFoundPlanetID() {
		writeNotFound(w, r)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (Controller) GetPlanet(w http.ResponseWriter, r *http.Request, id PlanetId) {
	if id == notFoundPlanetID() {
		writeNotFound(w, r)
		return
	}
	writeJSON(w, r, http.StatusOK, defaultPlanet(id))
}

func (Controller) ReplacePlanet(w http.ResponseWriter, r *http.Request, id PlanetId) {
	if id == notFoundPlanetID() {
		writeNotFound(w, r)
		return
	}
	writeJSON(w, r, http.StatusOK, defaultPlanet(id))
}

func defaultPlanet(id uuid.UUID) Planet {
	composition := PlanetCompositionRock
	temperature := float32(15)
	return Planet{
		AverageSurfaceTemperature: &temperature,
		Composition:               &composition,
		Diameter:                  12_742_000,
		DistanceFromSun:           149_600_000_000,
		Id:                        id,
	}
}

func writeNotFound(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, r, http.StatusNotFound, Error{
		Code:    "NOT_FOUND",
		Message: "No planet exists with the requested ID.",
	})
}

func writeJSON(w http.ResponseWriter, r *http.Request, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(value); err != nil {
		slog.ErrorContext(r.Context(), "failed to encode response", "error", err)
	}
}
