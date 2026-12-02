package dto

type AllocateTripRequest struct {
	DriverRegistration string `json:"driver_registration"`
	VehiclePrefix      string `json:"vehicle_prefix"`
}

type AllocateTripResponse struct {
	TripID             int64  `json:"trip_id"`
	DriverRegistration string `json:"driver_registration"`
	VehiclePrefix      string `json:"vehicle_prefix"`
	Status             string `json:"status"`
	Message            string `json:"message"`
}
