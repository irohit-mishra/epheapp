package services

import (
	"math"

	"hyperlocal-chat-app/models"
)

// LocationService provides geospatial operations and calculations
type LocationService struct {
	roomRepo RoomRepository
}

// RoomRepository interface for dependency injection
type RoomRepository interface {
	FindNearbyRooms(location models.GeoPoint, maxDistanceMeters int) ([]*models.Room, error)
}

// NewLocationService creates a new LocationService instance
func NewLocationService(roomRepo RoomRepository) *LocationService {
	return &LocationService{
		roomRepo: roomRepo,
	}
}

// NewLocationServiceWithoutRepo creates a LocationService for utility functions only
func NewLocationServiceWithoutRepo() *LocationService {
	return &LocationService{}
}

// CalculateDistance calculates the distance between two geographic points using the Haversine formula
// Returns distance in meters
func (ls *LocationService) CalculateDistance(point1, point2 models.GeoPoint) float64 {
	const earthRadiusKm = 6371.0

	// Convert degrees to radians
	lat1Rad := toRadians(point1.Latitude())
	lon1Rad := toRadians(point1.Longitude())
	lat2Rad := toRadians(point2.Latitude())
	lon2Rad := toRadians(point2.Longitude())

	// Calculate differences
	deltaLat := lat2Rad - lat1Rad
	deltaLon := lon2Rad - lon1Rad

	// Haversine formula
	a := math.Sin(deltaLat/2)*math.Sin(deltaLat/2) +
		math.Cos(lat1Rad)*math.Cos(lat2Rad)*
			math.Sin(deltaLon/2)*math.Sin(deltaLon/2)

	c := 2 * math.Atan2(math.Sqrt(a), math.Sqrt(1-a))

	// Distance in kilometers, convert to meters
	distanceKm := earthRadiusKm * c
	return distanceKm * 1000
}

// IsWithinRadius checks if a user location is within the specified radius of a room location
func (ls *LocationService) IsWithinRadius(userLocation, roomLocation models.GeoPoint, radiusMeters int) bool {
	distance := ls.CalculateDistance(userLocation, roomLocation)
	return distance <= float64(radiusMeters)
}

// ValidateRadius checks if the radius value is within acceptable bounds
func (ls *LocationService) ValidateRadius(radius int) error {
	const (
		minRadius = 10   // 10 meters minimum
		maxRadius = 1000 // 1000 meters maximum as per requirements
	)

	if radius < minRadius {
		return models.NewValidationError("radius", "radius must be at least 10 meters")
	}

	if radius > maxRadius {
		return models.NewValidationError("radius", "radius cannot exceed 1000 meters")
	}

	return nil
}

// ValidateCoordinates validates that the given coordinates are valid geographic coordinates
func (ls *LocationService) ValidateCoordinates(longitude, latitude float64) error {
	_, err := models.NewGeoPoint(longitude, latitude)
	return err
}

// ValidateGeoPoint validates a complete GeoPoint structure
func (ls *LocationService) ValidateGeoPoint(point models.GeoPoint) error {
	return point.IsValid()
}

// toRadians converts degrees to radians
func toRadians(degrees float64) float64 {
	return degrees * math.Pi / 180
}

// toDegrees converts radians to degrees
func toDegrees(radians float64) float64 {
	return radians * 180 / math.Pi
}

// FindNearbyRooms finds rooms within the specified distance using MongoDB geospatial queries
func (ls *LocationService) FindNearbyRooms(location models.GeoPoint, maxDistanceMeters int) ([]*models.Room, error) {
	if ls.roomRepo == nil {
		return nil, models.NewValidationError("roomRepo", "room repository not initialized")
	}

	// Validate the location first
	if err := ls.ValidateGeoPoint(location); err != nil {
		return nil, err
	}

	// Validate the distance parameter
	if maxDistanceMeters <= 0 {
		return nil, models.NewValidationError("maxDistance", "maximum distance must be positive")
	}

	if maxDistanceMeters > 10000 { // 10km limit for performance
		return nil, models.NewValidationError("maxDistance", "maximum distance cannot exceed 10000 meters")
	}

	return ls.roomRepo.FindNearbyRooms(location, maxDistanceMeters)
}

// FilterRoomsByDistance filters rooms by distance and returns them with distance information
func (ls *LocationService) FilterRoomsByDistance(userLocation models.GeoPoint, rooms []*models.Room, maxDistanceMeters int) ([]*RoomWithDistance, error) {
	if err := ls.ValidateGeoPoint(userLocation); err != nil {
		return nil, err
	}

	var filteredRooms []*RoomWithDistance
	for _, room := range rooms {
		distance := ls.CalculateDistance(userLocation, room.Location)
		if distance <= float64(maxDistanceMeters) {
			filteredRooms = append(filteredRooms, &RoomWithDistance{
				Room:     room,
				Distance: distance,
			})
		}
	}

	return filteredRooms, nil
}

// RoomWithDistance represents a room with its calculated distance
type RoomWithDistance struct {
	Room     *models.Room `json:"room"`
	Distance float64      `json:"distance"` // Distance in meters
}