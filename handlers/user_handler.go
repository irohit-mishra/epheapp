package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"hyperlocal-chat-app/models"
	"hyperlocal-chat-app/services"
)

// UserHandler handles user-related HTTP requests
type UserHandler struct {
	userService services.UserService
}

// NewUserHandler creates a new user handler
func NewUserHandler(userService services.UserService) *UserHandler {
	return &UserHandler{
		userService: userService,
	}
}

// CreateUserRequest represents the request body for creating a user
type CreateUserRequest struct {
	Longitude float64 `json:"longitude" binding:"required"`
	Latitude  float64 `json:"latitude" binding:"required"`
}

// UpdateLocationRequest represents the request body for updating user location
type UpdateLocationRequest struct {
	Longitude float64 `json:"longitude" binding:"required"`
	Latitude  float64 `json:"latitude" binding:"required"`
}

// UserResponse represents the response for user operations
type UserResponse struct {
	ID        string  `json:"id"`
	Username  string  `json:"username"`
	SessionID string  `json:"session_id"`
	Location  LocationResponse `json:"location"`
	CreatedAt string  `json:"created_at"`
	LastActive string `json:"last_active"`
}

// LocationResponse represents location data in API responses
type LocationResponse struct {
	Longitude float64 `json:"longitude"`
	Latitude  float64 `json:"latitude"`
}

// CreateUser handles POST /api/users - creates a new user
func (h *UserHandler) CreateUser(c *gin.Context) {
	var req CreateUserRequest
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

	// Generate user
	user, err := h.userService.GenerateUser(*location)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to create user",
			"details": err.Error(),
		})
		return
	}

	// Convert to response format
	response := h.userToResponse(user)
	
	c.JSON(http.StatusCreated, response)
}

// UpdateLocation handles PUT /api/users/location - updates user location
func (h *UserHandler) UpdateLocation(c *gin.Context) {
	sessionID := c.GetString("session_id")
	if sessionID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "Session ID required",
		})
		return
	}

	var req UpdateLocationRequest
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

	// Update user location
	err = h.userService.UpdateLocation(sessionID, *location)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to update location",
			"details": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Location updated successfully",
	})
}

// GetMe handles GET /api/users/me - retrieves current user info
func (h *UserHandler) GetMe(c *gin.Context) {
	sessionID := c.GetString("session_id")
	if sessionID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "Session ID required",
		})
		return
	}

	// Get user by session ID
	user, err := h.userService.GetUser(sessionID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "User not found",
			"details": err.Error(),
		})
		return
	}

	// Convert to response format
	response := h.userToResponse(user)
	
	c.JSON(http.StatusOK, response)
}

// userToResponse converts a User model to UserResponse
func (h *UserHandler) userToResponse(user *models.User) UserResponse {
	return UserResponse{
		ID:        user.ID.Hex(),
		Username:  user.Username,
		SessionID: user.SessionID,
		Location: LocationResponse{
			Longitude: user.Location.Longitude(),
			Latitude:  user.Location.Latitude(),
		},
		CreatedAt:  user.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
		LastActive: user.LastActive.Format("2006-01-02T15:04:05Z07:00"),
	}
}