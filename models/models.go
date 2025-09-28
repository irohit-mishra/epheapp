// Package models contains all data structures and validation logic for the hyperlocal chat application
package models

// This file serves as the main entry point for the models package
// All model types, validation functions, and related utilities are defined in separate files:
//
// - types.go: Basic types like RoomMode, GeoPoint, and ValidationError
// - user.go: User model and related functionality
// - room.go: Room model and related functionality  
// - message.go: Message model and related functionality
// - user_room_history.go: UserRoomHistory model and related functionality
//
// All models include comprehensive validation methods to ensure data integrity
// and proper BSON tags for MongoDB serialization.