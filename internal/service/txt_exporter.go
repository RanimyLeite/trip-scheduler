package service

import (
	"bytes"
	"fmt"
	"strings"
	"time"

	"github.com/RanimyLeite/trip-scheduler/internal/repository"
)

type ExportCounts struct {
	Total     int
	Cancelled int
	Pending   int
}

type TXTExporter struct{}

func NewTXTExporter() *TXTExporter {
	return &TXTExporter{}
}

func (e *TXTExporter) Export(
	garageCode string,
	date string,
	trips []repository.DailyScheduleTripData,
	generatedAt time.Time,
) ([]byte, ExportCounts, error) {

	var counts ExportCounts
	counts.Total = len(trips)

	// Cabeçalho.
	header, err := buildHeader(
		garageCode,
		date,
		generatedAt,
	)
	if err != nil {
		return nil, counts, err
	}

	lines := make([]string, 0, len(trips)+2)
	lines = append(lines, header)

	// Detalhes.
	for i, trip := range trips {
		sequence := i + 1

		detail, status, err := buildDetail(sequence, trip)
		if err != nil {
			return nil, counts, fmt.Errorf(
				"build detail for trip %s: %w",
				trip.ExternalID,
				err,
			)
		}

		switch status {
		case "C":
			counts.Cancelled++
		case "P":
			counts.Pending++
		}

		lines = append(lines, detail)
	}

	// Rodapé.
	footer, err := buildFooter(counts)
	if err != nil {
		return nil, counts, err
	}

	lines = append(lines, footer)

	// Valida todos os registros antes de gerar o arquivo.
	for i, line := range lines {
		if err := validateRecord(line); err != nil {
			return nil, counts, fmt.Errorf(
				"invalid record at line %d: %w",
				i+1,
				err,
			)
		}
	}

	// O arquivo termina com LF.
	var buffer bytes.Buffer

	for _, line := range lines {
		buffer.WriteString(line)
		buffer.WriteByte('\n')
	}

	return buffer.Bytes(), counts, nil
}

func buildHeader(
	garageCode string,
	date string,
	generatedAt time.Time,
) (string, error) {

	garageField, err := rightPad(garageCode, 6)
	if err != nil {
		return "", fmt.Errorf("garage code: %w", err)
	}

	parsedDate, err := time.Parse("2006-01-02", date)
	if err != nil {
		return "", fmt.Errorf("invalid date: %w", err)
	}

	dateField := parsedDate.Format("20060102")
	generatedField := generatedAt.UTC().Format("20060102150405")

	record := "1" +
		garageField +
		dateField +
		generatedField +
		strings.Repeat(" ", 51)

	return record, validateRecord(record)
}

func buildDetail(
	sequence int,
	trip repository.DailyScheduleTripData,
) (string, string, error) {

	sequenceField, err := leftPad(fmt.Sprintf("%d", sequence), 6, "0")
	if err != nil {
		return "", "", fmt.Errorf("sequence: %w", err)
	}

	externalID, err := rightPad(trip.ExternalID, 12)
	if err != nil {
		return "", "", fmt.Errorf("external id: %w", err)
	}

	lineCode, err := rightPad(trip.LineCode, 6)
	if err != nil {
		return "", "", fmt.Errorf("line code: %w", err)
	}

	originCode, err := exactWidth(trip.OriginCode, 3)
	if err != nil {
		return "", "", fmt.Errorf("origin code: %w", err)
	}

	destinationCode, err := exactWidth(trip.DestinationCode, 3)
	if err != nil {
		return "", "", fmt.Errorf("destination code: %w", err)
	}

	originLocation, err := time.LoadLocation(trip.OriginTimezone)
	if err != nil {
		return "", "", fmt.Errorf("origin timezone: %w", err)
	}

	destinationLocation, err := time.LoadLocation(trip.DestinationTimezone)
	if err != nil {
		return "", "", fmt.Errorf("destination timezone: %w", err)
	}

	departureField := trip.DepartureAt.
		In(originLocation).
		Format("200601021504")

	arrivalField := trip.ExpectedArrivalAt.
		In(destinationLocation).
		Format("200601021504")

	driverField := "00000000"
	vehicleField := "      "

	if trip.HasAllocation {
		driverField, err = leftPad(
			trip.DriverRegistration,
			8,
			"0",
		)
		if err != nil {
			return "", "", fmt.Errorf("driver registration: %w", err)
		}

		vehicleField, err = rightPad(trip.VehiclePrefix, 6)
		if err != nil {
			return "", "", fmt.Errorf("vehicle prefix: %w", err)
		}
	}

	status := "A"

	if trip.Status == "cancelled" {
		status = "C"
	} else if !trip.HasAllocation {
		status = "P"
	}

	record := "2" +
		sequenceField +
		externalID +
		lineCode +
		originCode +
		destinationCode +
		departureField +
		arrivalField +
		driverField +
		vehicleField +
		status +
		strings.Repeat(" ", 10)

	if err := validateRecord(record); err != nil {
		return "", "", err
	}

	return record, status, nil
}

func buildFooter(counts ExportCounts) (string, error) {
	totalField, err := leftPad(
		fmt.Sprintf("%d", counts.Total),
		6,
		"0",
	)
	if err != nil {
		return "", fmt.Errorf("total count: %w", err)
	}

	cancelledField, err := leftPad(
		fmt.Sprintf("%d", counts.Cancelled),
		6,
		"0",
	)
	if err != nil {
		return "", fmt.Errorf("cancelled count: %w", err)
	}

	pendingField, err := leftPad(
		fmt.Sprintf("%d", counts.Pending),
		6,
		"0",
	)
	if err != nil {
		return "", fmt.Errorf("pending count: %w", err)
	}

	record := "9" +
		totalField +
		cancelledField +
		pendingField +
		strings.Repeat(" ", 61)

	return record, validateRecord(record)
}

func rightPad(value string, width int) (string, error) {
	if err := validateASCII(value); err != nil {
		return "", err
	}

	if len(value) > width {
		return "", fmt.Errorf(
			"value exceeds maximum width of %d bytes",
			width,
		)
	}

	return value + strings.Repeat(" ", width-len(value)), nil
}

func leftPad(value string, width int, padding string) (string, error) {
	if err := validateASCII(value); err != nil {
		return "", err
	}

	if len(value) > width {
		return "", fmt.Errorf(
			"value exceeds maximum width of %d bytes",
			width,
		)
	}

	return strings.Repeat(padding, width-len(value)) + value, nil
}

func exactWidth(value string, width int) (string, error) {
	if err := validateASCII(value); err != nil {
		return "", err
	}

	if len(value) != width {
		return "", fmt.Errorf(
			"expected exactly %d bytes, got %d",
			width,
			len(value),
		)
	}

	return value, nil
}

func validateASCII(value string) error {
	for i := 0; i < len(value); i++ {
		if value[i] > 127 {
			return fmt.Errorf("non-ASCII character detected")
		}
	}

	return nil
}

func validateRecord(record string) error {
	if len(record) != 80 {
		return fmt.Errorf(
			"record must contain exactly 80 bytes, got %d",
			len(record),
		)
	}

	return validateASCII(record)
}
