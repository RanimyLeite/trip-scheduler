package dto

type DailyScheduleResponse struct {
	GarageCode string              `json:"garage_code"`
	GarageName string              `json:"garage_name"`
	Date       string              `json:"date"`
	Trips      []DailyScheduleTrip `json:"trips"`
}

type DailyScheduleTrip struct {
	ID                int64            `json:"id"`
	ExternalID        string           `json:"external_id"`
	LineCode          string           `json:"line_code"`
	Origin            TerminalSchedule `json:"origin"`
	Destination       TerminalSchedule `json:"destination"`
	DepartureAt       string           `json:"departure_at"`
	ExpectedArrivalAt string           `json:"expected_arrival_at"`
	Status            string           `json:"status"`
	Allocation        *TripAllocation  `json:"allocation"`
}

type TerminalSchedule struct {
	Code     string `json:"code"`
	City     string `json:"city"`
	Timezone string `json:"timezone"`
}

type TripAllocation struct {
	DriverRegistration string `json:"driver_registration"`
	DriverName         string `json:"driver_name"`
	VehiclePrefix      string `json:"vehicle_prefix"`
}
