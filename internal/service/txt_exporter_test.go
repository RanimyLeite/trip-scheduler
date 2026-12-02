package service

import (
	"strings"
	"testing"
	"time"
	_ "time/tzdata"

	"github.com/RanimyLeite/trip-scheduler/internal/repository"
)

func TestTXTExporter_FixedWidthLayout(t *testing.T) {
	exporter := NewTXTExporter()

	trip := repository.DailyScheduleTripData{
		ExternalID:          "TRIP00000001",
		LineCode:            "BSBFOR",
		OriginCode:          "BSB",
		OriginTimezone:      "America/Sao_Paulo",
		DestinationCode:     "FOR",
		DestinationTimezone: "America/Fortaleza",
		DepartureAt:         time.Date(2026, 12, 10, 11, 0, 0, 0, time.UTC),
		ExpectedArrivalAt:   time.Date(2026, 12, 10, 18, 0, 0, 0, time.UTC),
		Status:              "scheduled",
	}

	content, counts, err := exporter.Export(
		"GAR001",
		"2026-12-10",
		[]repository.DailyScheduleTripData{trip},
		time.Date(2026, 12, 1, 15, 0, 0, 0, time.UTC),
	)
	if err != nil {
		t.Fatalf("export: %v", err)
	}

	if counts.Total != 1 || counts.Pending != 1 || counts.Cancelled != 0 {
		t.Fatalf("unexpected counts: %+v", counts)
	}

	lines := recordLines(t, content)

	header := "1" +
		"GAR001" +
		"20261210" +
		"20261201150000" +
		strings.Repeat(" ", 51)

	detail := "2" +
		"000001" +
		"TRIP00000001" +
		"BSBFOR" +
		"BSB" +
		"FOR" +
		"202612100800" +
		"202612101500" +
		"00000000" +
		"      " +
		"P" +
		strings.Repeat(" ", 10)

	footer := "9" +
		"000001" +
		"000000" +
		"000001" +
		strings.Repeat(" ", 61)

	if lines[0] != header {
		t.Fatalf("header mismatch:\n got %q\nwant %q", lines[0], header)
	}

	if lines[1] != detail {
		t.Fatalf("detail mismatch:\n got %q\nwant %q", lines[1], detail)
	}

	if lines[2] != footer {
		t.Fatalf("footer mismatch:\n got %q\nwant %q", lines[2], footer)
	}
}

func TestTXTExporter_EmptySchedule(t *testing.T) {
	exporter := NewTXTExporter()

	content, counts, err := exporter.Export(
		"GAR001",
		"2026-12-10",
		nil,
		time.Date(2026, 12, 1, 15, 0, 0, 0, time.UTC),
	)
	if err != nil {
		t.Fatalf("export: %v", err)
	}

	if counts.Total != 0 || counts.Cancelled != 0 || counts.Pending != 0 {
		t.Fatalf("unexpected counts: %+v", counts)
	}

	lines := recordLines(t, content)
	if len(lines) != 2 {
		t.Fatalf("expected header and footer, got %d lines", len(lines))
	}

	if lines[0][0] != '1' || lines[1][0] != '9' {
		t.Fatalf("unexpected record types: %q %q", lines[0][0], lines[1][0])
	}

	if lines[1][:19] != "9000000000000000000" {
		t.Fatalf("unexpected empty footer: %q", lines[1])
	}
}

func TestTXTExporter_RejectsFieldWiderThanLayout(t *testing.T) {
	exporter := NewTXTExporter()

	_, _, err := exporter.Export(
		"GAR001",
		"2026-12-10",
		[]repository.DailyScheduleTripData{{
			ExternalID:          "TRIP000000001",
			LineCode:            "BSBFOR",
			OriginCode:          "BSB",
			OriginTimezone:      "America/Sao_Paulo",
			DestinationCode:     "FOR",
			DestinationTimezone: "America/Fortaleza",
			DepartureAt:         time.Date(2026, 12, 10, 11, 0, 0, 0, time.UTC),
			ExpectedArrivalAt:   time.Date(2026, 12, 10, 18, 0, 0, 0, time.UTC),
			Status:              "scheduled",
		}},
		time.Date(2026, 12, 1, 15, 0, 0, 0, time.UTC),
	)

	if err == nil {
		t.Fatal("expected error when external id exceeds 12 bytes")
	}
}

func recordLines(t *testing.T, content []byte) []string {
	t.Helper()

	if len(content) == 0 || content[len(content)-1] != '\n' {
		t.Fatal("file must end with LF")
	}

	lines := strings.Split(strings.TrimSuffix(string(content), "\n"), "\n")
	for i, line := range lines {
		if len(line) != 80 {
			t.Fatalf("line %d must have 80 bytes, got %d", i+1, len(line))
		}
	}

	return lines
}
