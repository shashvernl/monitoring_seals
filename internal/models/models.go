package models

import "time"

type SealSpecies struct {
	ID          uint64
	Name        string
	LatinName   string
	Description string
	Habitat     string
}

type ObservationRegion struct {
	ID        uint64
	Name      string
	Latitude  float64
	Longitude float64
}

type SealSighting struct {
	ID           uint64
	SpeciesID    uint64
	RegionID     uint64
	SightingDate time.Time
	Count        int
	Latitude     float64
	Longitude    float64
	Notes        string
}

type SealStatistics struct {
	TotalSightings       uint64
	TotalAnimalsObserved uint64
	AverageCount         float64
	MinCount             int
	MaxCount             int
}

type SealSightingEvent struct {
	EventType  string
	SightingID uint64
	SpeciesID  uint64
	RegionID   uint64
}
type SealSightingFilter struct {
	ID        *uint64
	SpeciesID *uint64
	RegionID  *uint64
	DateFrom  *time.Time
	DateTo    *time.Time
}
