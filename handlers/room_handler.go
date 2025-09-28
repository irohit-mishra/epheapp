package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"hyperlocal-chat-app/models"
	"hyperlocal-chat-app/services"
)

// RoomHandler handles room-related HTTP requests
type RoomHandler struct {
	roomService services.RoomServiceInterface
}

// NewRoomHandler creates a new room handler
func NewRoomHandler(roomService services.RoomServiceInterface) *RoomHandler {
	return &RoomHandler{
		roomService: roomService,
	}
}

// CreateRoomRequest represents the API request for creating a room
type CreateRoomAPIRequest struct {
	Name        string  `json:"name" binding:"required"`
	Description string  `json:"description"`
	Longitude   float64 `json:"longitude" binding:"required"`
	Latitude    float64 `json:"latitude" binding:"required"`
	Radius      int     `json:"radius" binding:"required,min=10,max=1000"`
	Duration    int     `json:"duration" binding:"required,min=1,max=24"`
	Mode        string  `json:"mode" binding:"required"`
}

// JoinRoomRequest represents the API request for joining a room
type JoinRoomRequest struct {
	RoomID    string  `json:"room_id" binding:"required"`
	Longitude float64 `json:"longitude" binding:"required"`
	Latitude  float64 `json:"latitude" binding:"required"`
}

// RoomResponse represents the API response for room operations
type RoomResponse struct {
	ID             string           `json:"id"`
	RoomID         string           `json:"room_id"`
	Name           string           `json:"name"`
	Description    string           `json:"description"`
	CreatorID      string           `json:"creator_id"`
	Location       LocationResponse `json:"location"`
	Radius         int              `json:"radius"`
	Duration       int              `json:"duration"`
	Mode           string           `json:"mode"`
	QRCode         string           `json:"qr_code"`
	Participants   []string         `json:"participants"`
	ParticipantCount int            `json:"participant_count"`
	CreatedAt      string           `json:"created_at"`
	ExpiresAt      string           `json:"expires_at"`
	IsActive       bool             `json:"is_active"`
	IsExpired      bool             `json:"is_expired"`
	TimeRemaining  string           `json:"time_remaining"`
}

// NearbyRoomsQuery represents query parameters for nearby rooms
type NearbyRoomsQuery struct {
	Longitude float64 `form:"longitude" binding:"required"`
	Latitude  float64 `form:"latitude" binding:"required"`
	Radius    int     `form:"radius,default=1000" binding:"min=10,max=5000"`
}

// CreateRoom handles POST /api/rooms - creates a new room
func (h *RoomHandler) CreateRoom(c *gin.Context) {
	sessionID := c.GetString("session_id")
	if sessionID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "Session ID required",
		})
		return
	}

	var req CreateRoomAPIRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid request body",
			"details": err.Error(),
		})
		return
	}

	// Create GeoPoint from coordinates
	location, err := models.NewGeoPoint(req.Longitude, req.Latitude)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid coordinates",
			"details": err.Error(),
		})
		return
	}

	// Validate room mode
	mode := models.RoomMode(req.Mode)
	if !mode.IsValid() {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid room mode",
			"details": "Mode must be 'interactive' or 'read_only'",
		})
		return
	}

	// Create room request
	createReq := models.CreateRoomRequest{
		Name:        req.Name,
		Description: req.Description,
		Location:    *location,
		Radius:      req.Radius,
		Duration:    req.Duration,
		Mode:        mode,
	}

	// Create room
	room, err := h.roomService.CreateRoom(createReq, sessionID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to create room",
			"details": err.Error(),
		})
		return
	}

	// Convert to response format
	response := h.roomToResponse(room)
	
	c.JSON(http.StatusCreated, response)
}

// JoinRoom handles POST /api/rooms/join - joins an existing room
func (h *RoomHandler) JoinRoom(c *gin.Context) {
	sessionID := c.GetString("session_id")
	if sessionID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "Session ID required",
		})
		return
	}

	var req JoinRoomRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid request body",
			"details": err.Error(),
		})
		return
	}

	// Create GeoPoint from coordinates
	location, err := models.NewGeoPoint(req.Longitude, req.Latitude)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid coordinates",
			"details": err.Error(),
		})
		return
	}

	// Join room
	room, err := h.roomService.JoinRoom(req.RoomID, sessionID, *location)
	if err != nil {
		if validationErr, ok := err.(*models.ValidationError); ok {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": "Validation error",
				"field": validationErr.Field,
				"details": validationErr.Message,
			})
			return
		}
		
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to join room",
			"details": err.Error(),
		})
		return
	}

	// Convert to response format
	response := h.roomToResponse(room)
	
	c.JSON(http.StatusOK, response)
}

// GetNearbyRooms handles GET /api/rooms/nearby - discovers nearby rooms
func (h *RoomHandler) GetNearbyRooms(c *gin.Context) {
	var query NearbyRoomsQuery
	if err := c.ShouldBindQuery(&query); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid query parameters",
			"details": err.Error(),
		})
		return
	}

	// Create GeoPoint from coordinates
	location, err := models.NewGeoPoint(query.Longitude, query.Latitude)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid coordinates",
			"details": err.Error(),
		})
		return
	}

	// Get nearby rooms
	rooms, err := h.roomService.GetNearbyRooms(*location, query.Radius)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to get nearby rooms",
			"details": err.Error(),
		})
		return
	}

	// Convert to response format
	var responses []RoomResponse
	for _, room := range rooms {
		responses = append(responses, h.roomToResponse(room))
	}

	c.JSON(http.StatusOK, gin.H{
		"rooms": responses,
		"count": len(responses),
	})
}

// GetRecentRooms handles GET /api/rooms/recent - gets user's recent rooms
func (h *RoomHandler) GetRecentRooms(c *gin.Context) {
	sessionID := c.GetString("session_id")
	if sessionID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "Session ID required",
		})
		return
	}

	// Get recent rooms
	rooms, err := h.roomService.GetRecentRooms(sessionID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to get recent rooms",
			"details": err.Error(),
		})
		return
	}

	// Convert to response format
	var responses []RoomResponse
	for _, room := range rooms {
		responses = append(responses, h.roomToResponse(room))
	}

	c.JSON(http.StatusOK, gin.H{
		"rooms": responses,
		"count": len(responses),
	})
}

// GetRoom handles GET /api/rooms/:id - gets room details
func (h *RoomHandler) GetRoom(c *gin.Context) {
	roomID := c.Param("id")
	if roomID == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Room ID required",
		})
		return
	}

	// Get room
	room, err := h.roomService.GetRoom(roomID)
	if err != nil {
		if validationErr, ok := err.(*models.ValidationError); ok {
			c.JSON(http.StatusNotFound, gin.H{
				"error": "Room not found",
				"details": validationErr.Message,
			})
			return
		}
		
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to get room",
			"details": err.Error(),
		})
		return
	}

	// Convert to response format
	response := h.roomToResponse(room)
	
	c.JSON(http.StatusOK, response)
}

// LeaveRoom handles DELETE /api/rooms/:id/leave - leaves a room
func (h *RoomHandler) LeaveRoom(c *gin.Context) {
	sessionID := c.GetString("session_id")
	if sessionID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "Session ID required",
		})
		return
	}

	roomID := c.Param("id")
	if roomID == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Room ID required",
		})
		return
	}

	// Leave room
	err := h.roomService.LeaveRoom(roomID, sessionID)
	if err != nil {
		if validationErr, ok := err.(*models.ValidationError); ok {
			c.JSON(http.StatusNotFound, gin.H{
				"error": "Room not found",
				"details": validationErr.Message,
			})
			return
		}
		
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to leave room",
			"details": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Successfully left room",
	})
}

// roomToResponse converts a Room model to RoomResponse
func (h *RoomHandler) roomToResponse(room *models.Room) RoomResponse {
	timeRemaining := "0s"
	if !room.IsExpired() {
		timeRemaining = room.TimeRemaining().String()
	}

	return RoomResponse{
		ID:          room.ID.Hex(),
		RoomID:      room.RoomID,
		Name:        room.Name,
		Description: room.Description,
		CreatorID:   room.CreatorID,
		Location: LocationResponse{
			Longitude: room.Location.Longitude(),
			Latitude:  room.Location.Latitude(),
		},
		Radius:           room.Radius,
		Duration:         room.Duration,
		Mode:             room.Mode.String(),
		QRCode:           room.QRCode,
		Participants:     room.Participants,
		ParticipantCount: room.ParticipantCount(),
		CreatedAt:        room.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
		ExpiresAt:        room.ExpiresAt.Format("2006-01-02T15:04:05Z07:00"),
		IsActive:         room.IsActive,
		IsExpired:        room.IsExpired(),
		TimeRemaining:    timeRemaining,
	}
}