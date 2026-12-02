package integration

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/RanimyLeite/trip-scheduler/internal/repository"
	"github.com/RanimyLeite/trip-scheduler/internal/service"
)

func TestExport_GeneratesValidFixedWidthFile(t *testing.T) {
	db := setupTestDB(t)
	resetDatabase(t, db)

	ctx := context.Background()

	createTestTrip(
		t,
		db,
		"TRIP00000051",
		time.Date(2026, 12, 10, 11, 0, 0, 0, time.UTC),
		time.Date(2026, 12, 10, 16, 0, 0, 0, time.UTC),
		"scheduled",
	)

	repo := repository.NewDailyScheduleRepository(db)

	var garageID int64

	err := db.QueryRow(ctx, `
		SELECT id FROM garages WHERE code = 'GAR001'
	`).Scan(&garageID)
	if err != nil {
		t.Fatalf("find garage: %v", err)
	}

	trips, err := repo.ListTrips(ctx, garageID, "2026-12-10")
	if err != nil {
		t.Fatalf("list trips: %v", err)
	}

	exporter := service.NewTXTExporter()

	content, counts, err := exporter.Export(
		"GAR001",
		"2026-12-10",
		trips,
		time.Date(2026, 12, 1, 15, 0, 0, 0, time.UTC),
	)
	if err != nil {
		t.Fatalf("export TXT: %v", err)
	}

	if counts.Total != 1 {
		t.Fatalf("expected one trip, got %d", counts.Total)
	}

	lines := strings.Split(
		strings.TrimSuffix(string(content), "\n"),
		"\n",
	)

	if len(lines) != 3 {
		t.Fatalf("expected 3 lines, got %d", len(lines))
	}

	for i, line := range lines {
		if len(line) != 80 {
			t.Errorf(
				"line %d must have 80 bytes, got %d",
				i+1,
				len(line),
			)
		}
	}

	if lines[0][0] != '1' {
		t.Error("first line must be header")
	}

	if lines[1][0] != '2' {
		t.Error("second line must be detail")
	}

	if lines[2][0] != '9' {
		t.Error("third line must be footer")
	}
}
