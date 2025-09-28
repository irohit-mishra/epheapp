package repository

import (
	"context"
	"fmt"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"

	"hyperlocal-chat-app/models"
)

// RoomRepository defines the interface for room data operations
type RoomRepository interface {
	Create(room *models.Room) error
	GetByID(id primitive.ObjectID) (*models.Room, error)
	GetByRoomID(roomID string) (*models.Room, error)
	Update(room *models.Room) error
	Delete(id primitive.ObjectID) error
	FindNearbyRooms(location models.GeoPoint, maxDistanceMeters int) ([]*models.Room, error)
	FindActiveRooms() ([]*models.Room, error)
	FindExpiredRooms() ([]*models.Room, error)
	AddParticipant(roomID string, userID string) error
	RemoveParticipant(roomID string, userID string) error
	GetRoomsByParticipant(userID string) ([]*models.Room, error)
}

// roomRepository implements the RoomRepository interface
type roomRepository struct {
	collection *mongo.Collection
}

// NewRoomRepository creates a new room repository instance
func NewRoomRepository(db *mongo.Database) RoomRepository {
	return &roomRepository{
		collection: db.Collection("rooms"),
	}
}

// Create inserts a new room into the database
func (r *roomRepository) Create(room *models.Room) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	result, err := r.collection.InsertOne(ctx, room)
	if err != nil {
		return fmt.Errorf("failed to insert room: %w", err)
	}

	// Update the room's ID with the inserted ID
	if oid, ok := result.InsertedID.(primitive.ObjectID); ok {
		room.ID = oid
	}

	return nil
}

// GetByID retrieves a room by its ObjectID
func (r *roomRepository) GetByID(id primitive.ObjectID) (*models.Room, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	var room models.Room
	err := r.collection.FindOne(ctx, bson.M{"_id": id}).Decode(&room)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to find room by ID: %w", err)
	}

	return &room, nil
}

// GetByRoomID retrieves a room by its 6-digit room ID
func (r *roomRepository) GetByRoomID(roomID string) (*models.Room, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	var room models.Room
	err := r.collection.FindOne(ctx, bson.M{"room_id": roomID}).Decode(&room)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to find room by room ID: %w", err)
	}

	return &room, nil
}

// Update updates an existing room in the database
func (r *roomRepository) Update(room *models.Room) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	filter := bson.M{"_id": room.ID}
	update := bson.M{
		"$set": bson.M{
			"name":         room.Name,
			"description":  room.Description,
			"location":     room.Location,
			"radius":       room.Radius,
			"duration":     room.Duration,
			"mode":         room.Mode,
			"participants": room.Participants,
			"expires_at":   room.ExpiresAt,
			"is_active":    room.IsActive,
		},
	}

	result, err := r.collection.UpdateOne(ctx, filter, update)
	if err != nil {
		return fmt.Errorf("failed to update room: %w", err)
	}

	if result.MatchedCount == 0 {
		return fmt.Errorf("room not found with ID: %s", room.ID.Hex())
	}

	return nil
}

// Delete removes a room from the database
func (r *roomRepository) Delete(id primitive.ObjectID) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	result, err := r.collection.DeleteOne(ctx, bson.M{"_id": id})
	if err != nil {
		return fmt.Errorf("failed to delete room: %w", err)
	}

	if result.DeletedCount == 0 {
		return fmt.Errorf("room not found with ID: %s", id.Hex())
	}

	return nil
}

// FindNearbyRooms finds active rooms within the specified distance from a location
func (r *roomRepository) FindNearbyRooms(location models.GeoPoint, maxDistanceMeters int) ([]*models.Room, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// MongoDB geospatial query using $geoNear aggregation
	pipeline := []bson.M{
		{
			"$geoNear": bson.M{
				"near": bson.M{
					"type":        "Point",
					"coordinates": location.Coordinates,
				},
				"distanceField": "distance",
				"maxDistance":   maxDistanceMeters,
				"spherical":     true,
				"query": bson.M{
					"is_active":  true,
					"expires_at": bson.M{"$gt": time.Now()},
				},
			},
		},
		{
			"$sort": bson.M{
				"distance": 1, // Sort by distance (closest first)
			},
		},
	}

	cursor, err := r.collection.Aggregate(ctx, pipeline)
	if err != nil {
		return nil, fmt.Errorf("failed to execute geospatial query: %w", err)
	}
	defer cursor.Close(ctx)

	var rooms []*models.Room
	for cursor.Next(ctx) {
		var room models.Room
		if err := cursor.Decode(&room); err != nil {
			return nil, fmt.Errorf("failed to decode room: %w", err)
		}
		rooms = append(rooms, &room)
	}

	if err := cursor.Err(); err != nil {
		return nil, fmt.Errorf("cursor error: %w", err)
	}

	return rooms, nil
}

// FindActiveRooms retrieves all currently active rooms
func (r *roomRepository) FindActiveRooms() ([]*models.Room, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	filter := bson.M{
		"is_active":  true,
		"expires_at": bson.M{"$gt": time.Now()},
	}

	// Sort by creation time (newest first)
	opts := options.Find().SetSort(bson.M{"created_at": -1})

	cursor, err := r.collection.Find(ctx, filter, opts)
	if err != nil {
		return nil, fmt.Errorf("failed to find active rooms: %w", err)
	}
	defer cursor.Close(ctx)

	var rooms []*models.Room
	for cursor.Next(ctx) {
		var room models.Room
		if err := cursor.Decode(&room); err != nil {
			return nil, fmt.Errorf("failed to decode room: %w", err)
		}
		rooms = append(rooms, &room)
	}

	if err := cursor.Err(); err != nil {
		return nil, fmt.Errorf("cursor error: %w", err)
	}

	return rooms, nil
}

// FindExpiredRooms retrieves rooms that have expired but are still marked as active
func (r *roomRepository) FindExpiredRooms() ([]*models.Room, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	filter := bson.M{
		"is_active":  true,
		"expires_at": bson.M{"$lte": time.Now()},
	}

	cursor, err := r.collection.Find(ctx, filter)
	if err != nil {
		return nil, fmt.Errorf("failed to find expired rooms: %w", err)
	}
	defer cursor.Close(ctx)

	var rooms []*models.Room
	for cursor.Next(ctx) {
		var room models.Room
		if err := cursor.Decode(&room); err != nil {
			return nil, fmt.Errorf("failed to decode room: %w", err)
		}
		rooms = append(rooms, &room)
	}

	if err := cursor.Err(); err != nil {
		return nil, fmt.Errorf("cursor error: %w", err)
	}

	return rooms, nil
}

// AddParticipant adds a user to a room's participant list
func (r *roomRepository) AddParticipant(roomID string, userID string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	filter := bson.M{"room_id": roomID}
	update := bson.M{
		"$addToSet": bson.M{
			"participants": userID,
		},
	}

	result, err := r.collection.UpdateOne(ctx, filter, update)
	if err != nil {
		return fmt.Errorf("failed to add participant to room: %w", err)
	}

	if result.MatchedCount == 0 {
		return fmt.Errorf("room not found with ID: %s", roomID)
	}

	return nil
}

// RemoveParticipant removes a user from a room's participant list
func (r *roomRepository) RemoveParticipant(roomID string, userID string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	filter := bson.M{"room_id": roomID}
	update := bson.M{
		"$pull": bson.M{
			"participants": userID,
		},
	}

	result, err := r.collection.UpdateOne(ctx, filter, update)
	if err != nil {
		return fmt.Errorf("failed to remove participant from room: %w", err)
	}

	if result.MatchedCount == 0 {
		return fmt.Errorf("room not found with ID: %s", roomID)
	}

	return nil
}

// GetRoomsByParticipant retrieves all active rooms where the user is a participant
func (r *roomRepository) GetRoomsByParticipant(userID string) ([]*models.Room, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	filter := bson.M{
		"participants": userID,
		"is_active":    true,
		"expires_at":   bson.M{"$gt": time.Now()},
	}

	// Sort by last activity (most recent first)
	opts := options.Find().SetSort(bson.M{"created_at": -1})

	cursor, err := r.collection.Find(ctx, filter, opts)
	if err != nil {
		return nil, fmt.Errorf("failed to find rooms by participant: %w", err)
	}
	defer cursor.Close(ctx)

	var rooms []*models.Room
	for cursor.Next(ctx) {
		var room models.Room
		if err := cursor.Decode(&room); err != nil {
			return nil, fmt.Errorf("failed to decode room: %w", err)
		}
		rooms = append(rooms, &room)
	}

	if err := cursor.Err(); err != nil {
		return nil, fmt.Errorf("cursor error: %w", err)
	}

	return rooms, nil
}