package services

import (
	"math"
	"testing"

	"hyperlocal-chat-app/models"
)

func TestNewLocationService(t *testing.T) {
	service := NewLocationServiceWithoutRepo()
	if service == nil {
		t.Fatal("NewLocationService should return a non-nil service")
	}
}

func TestNewLocationServiceWithRepo(t *testing.T) {
	mockRepo := &mockRoomRepository{}
	service := NewLocationService(mockRepo)
	if service == nil {
		t.Fatal("NewLocationService should return a non-nil service")
	}
	if service.roomRepo == nil {
		t.Fatal("Room repository should be set")
	}
}

// Mock repository for testing
type mockRoomRepository struct {
	rooms []*models.Room
}

func (m *mockRoomRepository) FindNearbyRooms(location models.GeoPoint, maxDistanceMeters int) ([]*models.Room, error) {
	return m.rooms, nil
}

func TestCalculateDistance(t *testing.T) {
	service := NewLocationServiceWithoutRepo()

	tests := []struct {
		name      string
		point1    models.GeoPoint
		point2    models.GeoPoint
		expected  float64
		tolerance float64
	}{
		{
			name: "Same location",
			point1: models.GeoPoint{
				Type:        "Point",
				Coordinates: [2]float64{-122.4194, 37.7749}, // San Francisco
			},
			point2: models.GeoPoint{
				Type:        "Point",
				Coordinates: [2]float64{-122.4194, 37.7749}, // San Francisco
			},
			expected:  0,
			tolerance: 0.1,
		},
		{
			name: "Short distance - within city",
			point1: models.GeoPoint{
				Type:        "Point",
				Coordinates: [2]float64{-122.4194, 37.7749}, // San Francisco
			},
			point2: models.GeoPoint{
				Type:        "Point",
				Coordinates: [2]float64{-122.4094, 37.7849}, // ~1.5km away
			},
			expected:  1500,
			tolerance: 100, // 100m tolerance
		},
		{
			name: "Medium distance - between cities",
			point1: models.GeoPoint{
				Type:        "Point",
				Coordinates: [2]float64{-122.4194, 37.7749}, // San Francisco
			},
			point2: models.GeoPoint{
				Type:        "Point",
				Coordinates: [2]float64{-122.0822, 37.4220}, // Palo Alto
			},
			expected:  50000,
			tolerance: 5000, // 5km tolerance
		},
		{
			name: "Cross equator",
			point1: models.GeoPoint{
				Type:        "Point",
				Coordinates: [2]float64{0, 1}, // 1 degree north of equator
			},
			point2: models.GeoPoint{
				Type:        "Point",
				Coordinates: [2]float64{0, -1}, // 1 degree south of equator
			},
			expected:  222390, // Approximately 222km
			tolerance: 1000,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			distance := service.CalculateDistance(tt.point1, tt.point2)
			
			if math.Abs(distance-tt.expected) > tt.tolerance {
				t.Errorf("CalculateDistance() = %v, expected %v ± %v", 
					distance, tt.expected, tt.tolerance)
			}
		})
	}
}

func TestIsWithinRadius(t *testing.T) {
	service := NewLocationServiceWithoutRepo()

	userLocation := models.GeoPoint{
		Type:        "Point",
		Coordinates: [2]float64{-122.4194, 37.7749}, // San Francisco
	}

	tests := []struct {
		name         string
		roomLocation models.GeoPoint
		radius       int
		expected     bool
	}{
		{
			name: "Same location - within radius",
			roomLocation: models.GeoPoint{
				Type:        "Point",
				Coordinates: [2]float64{-122.4194, 37.7749},
			},
			radius:   100,
			expected: true,
		},
		{
			name: "Close location - within radius",
			roomLocation: models.GeoPoint{
				Type:        "Point",
				Coordinates: [2]float64{-122.4184, 37.7759}, // ~100m away
			},
			radius:   200,
			expected: true,
		},
		{
			name: "Far location - outside radius",
			roomLocation: models.GeoPoint{
				Type:        "Point",
				Coordinates: [2]float64{-122.4094, 37.7849}, // ~1.5km away
			},
			radius:   1000,
			expected: false,
		},
		{
			name: "Edge case - exactly at radius boundary",
			roomLocation: models.GeoPoint{
				Type:        "Point",
				Coordinates: [2]float64{-122.4094, 37.7849}, // ~1.5km away
			},
			radius:   1500,
			expected: true, // Should be within due to tolerance
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := service.IsWithinRadius(userLocation, tt.roomLocation, tt.radius)
			if result != tt.expected {
				distance := service.CalculateDistance(userLocation, tt.roomLocation)
				t.Errorf("IsWithinRadius() = %v, expected %v (distance: %.2fm, radius: %dm)", 
					result, tt.expected, distance, tt.radius)
			}
		})
	}
}

func TestValidateRadius(t *testing.T) {
	service := NewLocationServiceWithoutRepo()

	tests := []struct {
		name      string
		radius    int
		expectErr bool
		errField  string
	}{
		{
			name:      "Valid radius - minimum",
			radius:    10,
			expectErr: false,
		},
		{
			name:      "Valid radius - medium",
			radius:    500,
			expectErr: false,
		},
		{
			name:      "Valid radius - maximum",
			radius:    1000,
			expectErr: false,
		},
		{
			name:      "Invalid radius - too small",
			radius:    5,
			expectErr: true,
			errField:  "radius",
		},
		{
			name:      "Invalid radius - too large",
			radius:    1500,
			expectErr: true,
			errField:  "radius",
		},
		{
			name:      "Invalid radius - zero",
			radius:    0,
			expectErr: true,
			errField:  "radius",
		},
		{
			name:      "Invalid radius - negative",
			radius:    -100,
			expectErr: true,
			errField:  "radius",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := service.ValidateRadius(tt.radius)
			
			if tt.expectErr {
				if err == nil {
					t.Errorf("ValidateRadius() expected error but got nil")
					return
				}
				
				if validationErr, ok := err.(*models.ValidationError); ok {
					if validationErr.Field != tt.errField {
						t.Errorf("ValidateRadius() error field = %v, expected %v", 
							validationErr.Field, tt.errField)
					}
				} else {
					t.Errorf("ValidateRadius() expected ValidationError but got %T", err)
				}
			} else {
				if err != nil {
					t.Errorf("ValidateRadius() unexpected error: %v", err)
				}
			}
		})
	}
}

func TestValidateCoordinates(t *testing.T) {
	service := NewLocationServiceWithoutRepo()

	tests := []struct {
		name      string
		longitude float64
		latitude  float64
		expectErr bool
	}{
		{
			name:      "Valid coordinates - San Francisco",
			longitude: -122.4194,
			latitude:  37.7749,
			expectErr: false,
		},
		{
			name:      "Valid coordinates - London",
			longitude: -0.1276,
			latitude:  51.5074,
			expectErr: false,
		},
		{
			name:      "Valid coordinates - equator and prime meridian",
			longitude: 0,
			latitude:  0,
			expectErr: false,
		},
		{
			name:      "Valid coordinates - extreme valid longitude",
			longitude: 180,
			latitude:  0,
			expectErr: false,
		},
		{
			name:      "Valid coordinates - extreme valid latitude",
			longitude: 0,
			latitude:  90,
			expectErr: false,
		},
		{
			name:      "Invalid longitude - too high",
			longitude: 181,
			latitude:  0,
			expectErr: true,
		},
		{
			name:      "Invalid longitude - too low",
			longitude: -181,
			latitude:  0,
			expectErr: true,
		},
		{
			name:      "Invalid latitude - too high",
			longitude: 0,
			latitude:  91,
			expectErr: true,
		},
		{
			name:      "Invalid latitude - too low",
			longitude: 0,
			latitude:  -91,
			expectErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := service.ValidateCoordinates(tt.longitude, tt.latitude)
			
			if tt.expectErr && err == nil {
				t.Errorf("ValidateCoordinates() expected error but got nil")
			} else if !tt.expectErr && err != nil {
				t.Errorf("ValidateCoordinates() unexpected error: %v", err)
			}
		})
	}
}

func TestValidateGeoPoint(t *testing.T) {
	service := NewLocationServiceWithoutRepo()

	tests := []struct {
		name      string
		point     models.GeoPoint
		expectErr bool
	}{
		{
			name: "Valid GeoPoint",
			point: models.GeoPoint{
				Type:        "Point",
				Coordinates: [2]float64{-122.4194, 37.7749},
			},
			expectErr: false,
		},
		{
			name: "Invalid type",
			point: models.GeoPoint{
				Type:        "LineString",
				Coordinates: [2]float64{-122.4194, 37.7749},
			},
			expectErr: true,
		},
		{
			name: "Invalid coordinates - too many",
			point: models.GeoPoint{
				Type:        "Point",
				Coordinates: [2]float64{181, 37.7749}, // Invalid longitude
			},
			expectErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := service.ValidateGeoPoint(tt.point)
			
			if tt.expectErr && err == nil {
				t.Errorf("ValidateGeoPoint() expected error but got nil")
			} else if !tt.expectErr && err != nil {
				t.Errorf("ValidateGeoPoint() unexpected error: %v", err)
			}
		})
	}
}

// Benchmark tests for performance validation
func BenchmarkCalculateDistance(b *testing.B) {
	service := NewLocationServiceWithoutRepo()
	point1 := models.GeoPoint{
		Type:        "Point",
		Coordinates: [2]float64{-122.4194, 37.7749},
	}
	point2 := models.GeoPoint{
		Type:        "Point",
		Coordinates: [2]float64{-122.4094, 37.7849},
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		service.CalculateDistance(point1, point2)
	}
}

func BenchmarkIsWithinRadius(b *testing.B) {
	service := NewLocationServiceWithoutRepo()
	userLocation := models.GeoPoint{
		Type:        "Point",
		Coordinates: [2]float64{-122.4194, 37.7749},
	}
	roomLocation := models.GeoPoint{
		Type:        "Point",
		Coordinates: [2]float64{-122.4094, 37.7849},
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		service.IsWithinRadius(userLocation, roomLocation, 1000)
	}
}

func TestFindNearbyRooms(t *testing.T) {
	location, _ := models.NewGeoPoint(-122.4194, 37.7749)
	
	mockRooms := []*models.Room{
		{
			RoomID:   "ROOM1",
			Name:     "Test Room 1",
			Location: *location,
		},
	}

	mockRepo := &mockRoomRepository{rooms: mockRooms}
	service := NewLocationService(mockRepo)

	tests := []struct {
		name        string
		location    models.GeoPoint
		maxDistance int
		expectErr   bool
		errField    string
	}{
		{
			name:        "Valid request",
			location:    *location,
			maxDistance: 1000,
			expectErr:   false,
		},
		{
			name: "Invalid location",
			location: models.GeoPoint{
				Type:        "Point",
				Coordinates: [2]float64{200, 37.7749}, // Invalid longitude
			},
			maxDistance: 1000,
			expectErr:   true,
		},
		{
			name:        "Zero distance",
			location:    *location,
			maxDistance: 0,
			expectErr:   true,
			errField:    "maxDistance",
		},
		{
			name:        "Negative distance",
			location:    *location,
			maxDistance: -100,
			expectErr:   true,
			errField:    "maxDistance",
		},
		{
			name:        "Distance too large",
			location:    *location,
			maxDistance: 15000,
			expectErr:   true,
			errField:    "maxDistance",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rooms, err := service.FindNearbyRooms(tt.location, tt.maxDistance)
			
			if tt.expectErr {
				if err == nil {
					t.Errorf("FindNearbyRooms() expected error but got nil")
					return
				}
				
				if tt.errField != "" {
					if validationErr, ok := err.(*models.ValidationError); ok {
						if validationErr.Field != tt.errField {
							t.Errorf("FindNearbyRooms() error field = %v, expected %v", 
								validationErr.Field, tt.errField)
						}
					}
				}
			} else {
				if err != nil {
					t.Errorf("FindNearbyRooms() unexpected error: %v", err)
					return
				}
				
				if len(rooms) != len(mockRooms) {
					t.Errorf("FindNearbyRooms() returned %d rooms, expected %d", 
						len(rooms), len(mockRooms))
				}
			}
		})
	}
}

func TestFindNearbyRooms_NoRepo(t *testing.T) {
	service := NewLocationServiceWithoutRepo()
	location, _ := models.NewGeoPoint(-122.4194, 37.7749)

	_, err := service.FindNearbyRooms(*location, 1000)
	if err == nil {
		t.Error("FindNearbyRooms() should return error when repository is not initialized")
	}

	if validationErr, ok := err.(*models.ValidationError); ok {
		if validationErr.Field != "roomRepo" {
			t.Errorf("Expected error field 'roomRepo', got '%s'", validationErr.Field)
		}
	} else {
		t.Errorf("Expected ValidationError, got %T", err)
	}
}

func TestFilterRoomsByDistance(t *testing.T) {
	service := NewLocationServiceWithoutRepo()

	userLocation, _ := models.NewGeoPoint(-122.4194, 37.7749)
	nearLocation, _ := models.NewGeoPoint(-122.4184, 37.7759)  // ~100m away
	farLocation, _ := models.NewGeoPoint(-122.4094, 37.7849)   // ~1.5km away

	rooms := []*models.Room{
		{
			RoomID:   "NEAR",
			Name:     "Near Room",
			Location: *nearLocation,
		},
		{
			RoomID:   "FAR",
			Name:     "Far Room", 
			Location: *farLocation,
		},
	}

	tests := []struct {
		name            string
		userLocation    models.GeoPoint
		maxDistance     int
		expectedCount   int
		expectedFirst   string
	}{
		{
			name:            "Filter within 200m - should include near room only",
			userLocation:    *userLocation,
			maxDistance:     200,
			expectedCount:   1,
			expectedFirst:   "NEAR",
		},
		{
			name:            "Filter within 2000m - should include both rooms",
			userLocation:    *userLocation,
			maxDistance:     2000,
			expectedCount:   2,
			expectedFirst:   "NEAR", // Closer room should be first
		},
		{
			name:            "Filter within 50m - should include no rooms",
			userLocation:    *userLocation,
			maxDistance:     50,
			expectedCount:   0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			filtered, err := service.FilterRoomsByDistance(tt.userLocation, rooms, tt.maxDistance)
			if err != nil {
				t.Fatalf("FilterRoomsByDistance() error: %v", err)
			}

			if len(filtered) != tt.expectedCount {
				t.Errorf("FilterRoomsByDistance() returned %d rooms, expected %d", 
					len(filtered), tt.expectedCount)
			}

			if tt.expectedCount > 0 && len(filtered) > 0 {
				if filtered[0].Room.RoomID != tt.expectedFirst {
					t.Errorf("FilterRoomsByDistance() first room = %s, expected %s", 
						filtered[0].Room.RoomID, tt.expectedFirst)
				}

				// Verify distance is calculated
				if filtered[0].Distance <= 0 {
					t.Error("FilterRoomsByDistance() distance should be positive")
				}
			}
		})
	}
}

func TestFilterRoomsByDistance_InvalidLocation(t *testing.T) {
	service := NewLocationServiceWithoutRepo()

	invalidLocation := models.GeoPoint{
		Type:        "Point",
		Coordinates: [2]float64{200, 37.7749}, // Invalid longitude
	}

	rooms := []*models.Room{}

	_, err := service.FilterRoomsByDistance(invalidLocation, rooms, 1000)
	if err == nil {
		t.Error("FilterRoomsByDistance() should return error for invalid location")
	}
}

func TestRoomWithDistance(t *testing.T) {
	location, _ := models.NewGeoPoint(-122.4194, 37.7749)
	room := &models.Room{
		RoomID:   "TEST",
		Name:     "Test Room",
		Location: *location,
	}

	roomWithDistance := &RoomWithDistance{
		Room:     room,
		Distance: 150.5,
	}

	if roomWithDistance.Room.RoomID != "TEST" {
		t.Errorf("Expected room ID 'TEST', got '%s'", roomWithDistance.Room.RoomID)
	}

	if roomWithDistance.Distance != 150.5 {
		t.Errorf("Expected distance 150.5, got %f", roomWithDistance.Distance)
	}
}