package planet

import (
	"context"
	"errors"

	"github.com/alicetotvs/planetapi/internal/planet/db"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
)

type sqlRepository struct {
	queries *db.Queries
}

func NewRepository(dbTx db.DBTX) Repository {
	return &sqlRepository{queries: db.New(dbTx)}
}

func (r *sqlRepository) CreatePlanet(ctx context.Context, arg Attributes) (Record, error) {
	record, err := r.queries.CreatePlanet(ctx, db.CreatePlanetParams{
		Diameter:                  arg.Diameter,
		DistanceFromSun:           arg.DistanceFromSun,
		AverageSurfaceTemperature: toPgFloat4(arg.AverageSurfaceTemperature),
		Composition:               toPgText(arg.Composition),
	})
	if err != nil {
		return Record{}, err
	}
	return fromDBPlanet(record)
}

func (r *sqlRepository) DeletePlanet(ctx context.Context, id uuid.UUID) error {
	return r.queries.DeletePlanet(ctx, toPgUUID(id))
}

func (r *sqlRepository) GetPlanet(ctx context.Context, id uuid.UUID) (Record, error) {
	record, err := r.queries.GetPlanet(ctx, toPgUUID(id))
	if err != nil {
		return Record{}, err
	}
	return fromDBPlanet(record)
}

func (r *sqlRepository) ListPlanets(ctx context.Context) ([]Record, error) {
	records, err := r.queries.ListPlanets(ctx)
	if err != nil {
		return nil, err
	}
	planets := make([]Record, 0, len(records))
	for _, record := range records {
		planet, err := fromDBPlanet(record)
		if err != nil {
			return nil, err
		}
		planets = append(planets, planet)
	}
	return planets, nil
}

func (r *sqlRepository) UpdatePlanet(ctx context.Context, arg Update) error {
	return r.queries.UpdatePlanet(ctx, db.UpdatePlanetParams{
		ID:                        toPgUUID(arg.ID),
		Diameter:                  arg.Diameter,
		DistanceFromSun:           arg.DistanceFromSun,
		AverageSurfaceTemperature: toPgFloat4(arg.AverageSurfaceTemperature),
		Composition:               toPgText(arg.Composition),
	})
}

func fromDBPlanet(record db.Planet) (Record, error) {
	if !record.ID.Valid {
		return Record{}, errors.New("database returned planet without an ID")
	}

	planet := Record{
		ID:              uuid.UUID(record.ID.Bytes),
		Diameter:        record.Diameter,
		DistanceFromSun: record.DistanceFromSun,
	}
	if record.AverageSurfaceTemperature.Valid {
		value := record.AverageSurfaceTemperature.Float32
		planet.AverageSurfaceTemperature = &value
	}
	if record.Composition.Valid {
		value := record.Composition.String
		planet.Composition = &value
	}
	return planet, nil
}

func toPgUUID(id uuid.UUID) pgtype.UUID {
	return pgtype.UUID{Bytes: [16]byte(id), Valid: true}
}

func toPgFloat4(value *float32) pgtype.Float4 {
	if value == nil {
		return pgtype.Float4{}
	}
	return pgtype.Float4{Float32: *value, Valid: true}
}

func toPgText(value *string) pgtype.Text {
	if value == nil {
		return pgtype.Text{}
	}
	return pgtype.Text{String: *value, Valid: true}
}
