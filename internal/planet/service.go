package planet

import (
	"context"

	"github.com/google/uuid"
)

type Service struct {
	repository Repository
}

type Record struct {
	ID                        uuid.UUID
	Diameter                  int64
	DistanceFromSun           int64
	AverageSurfaceTemperature *float32
	Composition               *string
}

type Attributes struct {
	Diameter                  int64
	DistanceFromSun           int64
	AverageSurfaceTemperature *float32
	Composition               *string
}

type Update struct {
	ID uuid.UUID
	Attributes
}

type Repository interface {
	CreatePlanet(ctx context.Context, arg Attributes) (Record, error)
	DeletePlanet(ctx context.Context, id uuid.UUID) error
	GetPlanet(ctx context.Context, id uuid.UUID) (Record, error)
	ListPlanets(ctx context.Context) ([]Record, error)
	UpdatePlanet(ctx context.Context, arg Update) error
}

func NewService(repo Repository) *Service {
	return &Service{repo}
}
