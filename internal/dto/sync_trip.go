package dto

type SyncTripsRequest struct {
	Trips []SyncTripRequest `json:"trips"`
}

type SyncTripRequest struct {
	ExternalID              string `json:"external_id"`
	GarageCode              string `json:"garage_code"`
	LineCode                string `json:"line_code"`
	OriginTerminalCode      string `json:"origin_terminal_code"`
	DestinationTerminalCode string `json:"destination_terminal_code"`

	DepartureAt       string `json:"departure_at"`
	ExpectedArrivalAt string `json:"expected_arrival_at"`

	Status    string `json:"status"`
	UpdatedAt string `json:"updated_at"`
}

type SyncTripsResponse struct {
	Total     int              `json:"total"`
	Processed int              `json:"processed"`
	Created   int              `json:"created"`
	Updated   int              `json:"updated"`
	Ignored   int              `json:"ignored"`
	Failed    int              `json:"failed"`
	Results   []SyncTripResult `json:"results"`
}

type SyncTripResult struct {
	ExternalID string `json:"external_id"`
	Status     string `json:"status"`
	Message    string `json:"message,omitempty"`
}
