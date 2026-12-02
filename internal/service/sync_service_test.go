package service

import (
	"testing"
	"time"
	_ "time/tzdata"
)

func TestParseLocalTime_Fortaleza(t *testing.T) {
	result, err := parseLocalTime(
		"2026-12-10T08:00:00",
		"America/Fortaleza",
	)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	expected := time.Date(2026, 12, 10, 11, 0, 0, 0, time.UTC)

	if !result.UTC().Equal(expected) {
		t.Fatalf("expected %v, got %v", expected, result.UTC())
	}
}

func TestParseLocalTime_BrasiliaDepartureAndFortalezaArrival(t *testing.T) {
	departure, err := parseLocalTime(
		"2026-12-10T08:00:00",
		"America/Sao_Paulo",
	)
	if err != nil {
		t.Fatalf("parse departure: %v", err)
	}

	arrival, err := parseLocalTime(
		"2026-12-10T15:00:00",
		"America/Fortaleza",
	)
	if err != nil {
		t.Fatalf("parse arrival: %v", err)
	}

	expectedDeparture := time.Date(2026, 12, 10, 11, 0, 0, 0, time.UTC)
	expectedArrival := time.Date(2026, 12, 10, 18, 0, 0, 0, time.UTC)

	if !departure.UTC().Equal(expectedDeparture) {
		t.Fatalf("departure = %v, want %v", departure.UTC(), expectedDeparture)
	}

	if !arrival.UTC().Equal(expectedArrival) {
		t.Fatalf("arrival = %v, want %v", arrival.UTC(), expectedArrival)
	}
}

func TestParseLocalTime_InvalidTimezone(t *testing.T) {
	_, err := parseLocalTime(
		"2026-12-10T08:00:00",
		"Invalid/Timezone",
	)

	if err == nil {
		t.Fatal("expected error for invalid timezone")
	}
}

func TestParseLocalTime_InvalidDate(t *testing.T) {
	_, err := parseLocalTime(
		"invalid-date",
		"America/Sao_Paulo",
	)

	if err == nil {
		t.Fatal("expected error for invalid date")
	}
}
