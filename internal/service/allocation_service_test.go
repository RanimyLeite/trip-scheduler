package service

import (
	"testing"

	"github.com/RanimyLeite/trip-scheduler/internal/dto"
)

func TestValidateAllocationRequest(t *testing.T) {
	tests := []struct {
		name               string
		driverRegistration string
		vehiclePrefix      string
		wantError          bool
	}{
		{
			name:               "valid allocation",
			driverRegistration: "12345678",
			vehiclePrefix:      "BUS001",
			wantError:          false,
		},
		{
			name:               "empty driver",
			driverRegistration: "",
			vehiclePrefix:      "BUS001",
			wantError:          true,
		},
		{
			name:               "driver with letters",
			driverRegistration: "1234ABCD",
			vehiclePrefix:      "BUS001",
			wantError:          true,
		},
		{
			name:               "driver too long",
			driverRegistration: "123456789",
			vehiclePrefix:      "BUS001",
			wantError:          true,
		},
		{
			name:               "empty vehicle",
			driverRegistration: "12345678",
			vehiclePrefix:      "",
			wantError:          true,
		},
		{
			name:               "vehicle too long",
			driverRegistration: "12345678",
			vehiclePrefix:      "BUS0001",
			wantError:          true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateAllocationRequest(dto.AllocateTripRequest{
				DriverRegistration: tt.driverRegistration,
				VehiclePrefix:      tt.vehiclePrefix,
			})

			if tt.wantError && err == nil {
				t.Fatal("expected validation error")
			}

			if !tt.wantError && err != nil {
				t.Fatalf("unexpected validation error: %v", err)
			}
		})
	}
}
