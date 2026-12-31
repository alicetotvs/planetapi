package planet

import (
	"testing"

	"github.com/alicetotvs/planetapi/internal/planet/db"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
)

func TestFromDBPlanet(t *testing.T) {
	id := uuid.MustParse("018f4f3c-2a1b-7d98-8a4e-210000000001")
	temperature := float32(15)
	composition := "rock"

	got, err := fromDBPlanet(db.Planet{
		ID:                        toPgUUID(id),
		Diameter:                  12_742_000,
		DistanceFromSun:           149_600_000_000,
		AverageSurfaceTemperature: pgtype.Float4{Float32: temperature, Valid: true},
		Composition:               pgtype.Text{String: composition, Valid: true},
	})
	if err != nil {
		t.Fatalf("convert database planet: %v", err)
	}
	if got.ID != id {
		t.Errorf("expected ID %s, got %s", id, got.ID)
	}
	if got.AverageSurfaceTemperature == nil || *got.AverageSurfaceTemperature != temperature {
		t.Errorf("expected average surface temperature %v, got %v", temperature, got.AverageSurfaceTemperature)
	}
	if got.Composition == nil || *got.Composition != composition {
		t.Errorf("expected composition %q, got %v", composition, got.Composition)
	}
}

func TestFromDBPlanetRejectsInvalidID(t *testing.T) {
	if _, err := fromDBPlanet(db.Planet{}); err == nil {
		t.Fatal("expected an error for a database planet with an invalid ID")
	}
}
