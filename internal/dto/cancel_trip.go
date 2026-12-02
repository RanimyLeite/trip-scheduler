package dto

type CancelTripResponse struct {
	TripID          int64  `json:"trip_id"`
	Status          string `json:"status"`
	Message         string `json:"message"`
	AlreadyCanceled bool   `json:"already_canceled"`
}
