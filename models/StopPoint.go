package models

type StopPoint struct {
	ID         string  `json:"id"`
	CommonName string  `json:"commonName"`
	Distance   float64 `json:"distance"`
	Lines      []Line  `json:"lines"`
}
