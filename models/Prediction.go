package models

type Prediction struct {
	ID              string `json:"id"`
	LineID          string `json:"lineId"`
	LineName        string `json:"lineName"`
	PlatformName    string `json:"platformName"`
	DestinationName string `json:"destinationName"`
	TimeToStation   int    `json:"timeToStation"` // Seconds
	ExpectedArrival string `json:"expectedArrival"`
}
