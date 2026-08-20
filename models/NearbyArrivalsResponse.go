package models

type NearbyArrivalsResponse struct {
	Latitude  float64        `json:"latitude"`
	Longitude float64        `json:"longitude"`
	Stops     []StopArrivals `json:"stops"`
}
