package sightingstorage

import "time" //тут мы связываем модели и столбцы таблиц в postgres

type SealSpecies struct {
	ID          uint64 `db:"id"`
	Name        string `db:"name"`
	LatinName   string `db:"latin_name"`
	Description string `db:"description"`
	Habitat     string `db:"habitat"`
}

type ObservationRegion struct {
	ID        uint64  `db:"id"`
	Name      string  `db:"name"`
	Latitude  float64 `db:"latitude"`
	Longitude float64 `db:"longitude"`
}

type SealSighting struct {
	ID           uint64    `db:"id"`
	SpeciesID    uint64    `db:"species_id"`
	RegionID     uint64    `db:"region_id"`
	SightingDate time.Time `db:"sighting_date"`
	Count        int       `db:"count"`
	Latitude     float64   `db:"latitude"`
	Longitude    float64   `db:"longitude"`
	Notes        string    `db:"notes"`
}

const (
	sealSpeciesTableName        = "seal_species"
	observationRegionsTableName = "observation_regions"
	sealSightingsTableName      = "seal_sightings"
)

const (
	IDColumnName           = "id"
	NameColumnName         = "name"
	LatinNameColumnName    = "latin_name"
	DescriptionColumnName  = "description"
	HabitatColumnName      = "habitat"
	SpeciesIDColumnName    = "species_id"
	RegionIDColumnName     = "region_id"
	SightingDateColumnName = "sighting_date"
	CountColumnName        = "count"
	LatitudeColumnName     = "latitude"
	LongitudeColumnName    = "longitude"
	NotesColumnName        = "notes"
)
