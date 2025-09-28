package models

import (
	"errors"
	"fmt"
)

// RoomMode represents the interaction mode of a room
type RoomMode string

const (
	Interactive RoomMode = "interactive"
	ReadOnly    RoomMode = "read_only"
)

// IsValid checks if the room mode is valid
func (rm RoomMode) IsValid() bool {
	return rm == Interactive || rm == ReadOnly
}

// String returns the string representation of RoomMode
func (rm RoomMode) String() string {
	return string(rm)
}

// GeoPoint represents a geographical point with longitude and latitude
type GeoPoint struct {
	Type        string    `bson:"type" json:"type"`
	Coordinates [2]float64 `bson:"coordinates" json:"coordinates"` // [longitude, latitude]
}

// NewGeoPoint creates a new GeoPoint with validation
func NewGeoPoint(longitude, latitude float64) (*GeoPoint, error) {
	if err := validateCoordinates(longitude, latitude); err != nil {
		return nil, err
	}

	return &GeoPoint{
		Type:        "Point",
		Coordinates: [2]float64{longitude, latitude},
	}, nil
}

// Longitude returns the longitude coordinate
func (gp *GeoPoint) Longitude() float64 {
	return gp.Coordinates[0]
}

// Latitude returns the latitude coordinate
func (gp *GeoPoint) Latitude() float64 {
	return gp.Coordinates[1]
}

// IsValid validates the GeoPoint structure
func (gp *GeoPoint) IsValid() error {
	if gp.Type != "Point" {
		return errors.New("invalid GeoPoint type, must be 'Point'")
	}

	if len(gp.Coordinates) != 2 {
		return errors.New("coordinates must contain exactly 2 elements")
	}

	return validateCoordinates(gp.Coordinates[0], gp.Coordinates[1])
}

// validateCoordinates validates longitude and latitude values
func validateCoordinates(longitude, latitude float64) error {
	if longitude < -180 || longitude > 180 {
		return fmt.Errorf("invalid longitude: %f, must be between -180 and 180", longitude)
	}

	if latitude < -90 || latitude > 90 {
		return fmt.Errorf("invalid latitude: %f, must be between -90 and 90", latitude)
	}

	return nil
}

// ValidationError represents a validation error
type ValidationError struct {
	Field   string
	Message string
}

func (ve ValidationError) Error() string {
	return fmt.Sprintf("validation error for field '%s': %s", ve.Field, ve.Message)
}

// NewValidationError creates a new validation error
func NewValidationError(field, message string) *ValidationError {
	return &ValidationError{
		Field:   field,
		Message: message,
	}
}