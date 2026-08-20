package models

type StopArrivals struct {
	StopID   string       `json:"stopId"`
	StopName string       `json:"stopName"`
	Distance float64      `json:"distanceMeters"`
	Arrivals []Prediction `json:"arrivals"`
}
