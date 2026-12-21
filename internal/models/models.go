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

const (
	SealSightingCreated = "seal_sighting_created"
	SealSightingUpdated = "seal_sighting_updated"
	SealSightingDeleted = "seal_sighting_deleted"
)

type SealSightingEvent struct {
	EventType  string `json:"event_type"`
	SightingID uint64 `json:"sighting_id"`
	SpeciesID  uint64 `json:"species_id,omitempty"`
	RegionID   uint64 `json:"region_id,omitempty"`
}
type SealSightingFilter struct {
	ID        *uint64
	SpeciesID *uint64
	RegionID  *uint64
	DateFrom  *time.Time
	DateTo    *time.Time
}
