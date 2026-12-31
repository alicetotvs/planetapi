package planet

import (
	"context"

	"github.com/google/uuid"
)

type sHandler struct {
	service *Service
}

func NewHandler(service *Service) *sHandler {
	return &sHandler{service}
}

func (sHandler) ListPlanets(_ context.Context, request ListPlanetsRequestObject) (ListPlanetsResponseObject, error) {
	limit := 10
	if request.Params.Limit != nil {
		limit = *request.Params.Limit
	}
	offset := 0
	if request.Params.Offset != nil {
		offset = *request.Params.Offset
	}

	items := []Planet{defaultPlanet(uuid.New())}
	if offset > 0 || limit == 0 {
		items = []Planet{}
	}
	return ListPlanets200JSONResponse(PlanetList{
		Items: items,
		Pagination: Pagination{
			Limit:  limit,
			Offset: offset,
			Total:  1,
		},
	}), nil
}

const missingID = "f8f4A0BB-C1Ae-7D98-baAC-bf1AEb4eabB6"

func notFoundPlanetID() uuid.UUID {
	return uuid.MustParse(missingID)
}

func (sHandler) CreatePlanet(_ context.Context, _ CreatePlanetRequestObject) (CreatePlanetResponseObject, error) {
	planet := defaultPlanet(uuid.New())
	location := basePath + "/planets/" + planet.Id.String()
	return CreatePlanet201JSONResponse{
		Body: planet,
		Headers: CreatePlanet201ResponseHeaders{
			Location: &location,
		},
	}, nil
}

func (sHandler) DeletePlanet(_ context.Context, request DeletePlanetRequestObject) (DeletePlanetResponseObject, error) {
	if request.Id == notFoundPlanetID() {
		return DeletePlanet404JSONResponse{NotFoundJSONResponse: notFoundPlanetError()}, nil
	}
	return DeletePlanet204Response{}, nil
}

func (sHandler) GetPlanet(_ context.Context, request GetPlanetRequestObject) (GetPlanetResponseObject, error) {
	if request.Id == notFoundPlanetID() {
		return GetPlanet404JSONResponse{NotFoundJSONResponse: notFoundPlanetError()}, nil
	}
	return GetPlanet200JSONResponse(defaultPlanet(request.Id)), nil
}

func (sHandler) ReplacePlanet(_ context.Context, request ReplacePlanetRequestObject) (ReplacePlanetResponseObject, error) {
	if request.Id == notFoundPlanetID() {
		return ReplacePlanet404JSONResponse{NotFoundJSONResponse: notFoundPlanetError()}, nil
	}
	return ReplacePlanet200JSONResponse(defaultPlanet(request.Id)), nil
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

func notFoundPlanetError() NotFoundJSONResponse {
	return NotFoundJSONResponse{
		Code:    notFoundErrorCode,
		Message: "No planet exists with the requested ID.",
	}
}
