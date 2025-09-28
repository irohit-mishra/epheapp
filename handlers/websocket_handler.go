package handlers

import (
	"encoding/json"
	"log"

	"github.com/gin-gonic/gin"
	"hyperlocal-chat-app/services"
)

// WebSocketHandler handles WebSocket-related HTTP endpoints
type WebSocketHandler struct {
	hub *WebSocketHub
}

// NewWebSocketHandler creates a new WebSocket handler
func NewWebSocketHandler(userService services.UserService, roomService services.RoomServiceInterface, messageService services.MessageServiceInterface) *WebSocketHandler {
	hub := NewWebSocketHub(userService, roomService, messageService)
	
	// Start the hub in a goroutine
	go hub.Run()
	
	return &WebSocketHandler{
		hub: hub,
	}
}

// HandleConnection handles WebSocket connection upgrades
func (h *WebSocketHandler) HandleConnection(c *gin.Context) {
	h.hub.HandleWebSocket(c)
}

// GetRoomStats returns statistics about active rooms and connections
func (h *WebSocketHandler) GetRoomStats(c *gin.Context) {
	roomID := c.Param("id")
	if roomID == "" {
		c.JSON(400, gin.H{"error": "Room ID required"})
		return
	}

	clientCount := h.hub.GetRoomClients(roomID)
	
	c.JSON(200, gin.H{
		"room_id":      roomID,
		"client_count": clientCount,
		"participants": h.hub.getRoomParticipants(roomID),
	})
}

// GetConnectionStats returns general connection statistics
func (h *WebSocketHandler) GetConnectionStats(c *gin.Context) {
	h.hub.mu.RLock()
	totalClients := len(h.hub.clients)
	totalRooms := len(h.hub.rooms)
	h.hub.mu.RUnlock()

	c.JSON(200, gin.H{
		"total_clients": totalClients,
		"total_rooms":   totalRooms,
	})
}

// DisconnectUser forcefully disconnects a user (admin function)
func (h *WebSocketHandler) DisconnectUser(c *gin.Context) {
	userID := c.Param("user_id")
	if userID == "" {
		c.JSON(400, gin.H{"error": "User ID required"})
		return
	}

	client := h.hub.GetClient(userID)
	if client == nil {
		c.JSON(404, gin.H{"error": "User not connected"})
		return
	}

	// Unregister the client
	h.hub.unregister <- client

	log.Printf("Admin disconnected user: %s (%s)", client.username, userID)

	c.JSON(200, gin.H{
		"message": "User disconnected",
		"user_id": userID,
	})
}

// BroadcastToRoom sends a message to all clients in a room (admin function)
func (h *WebSocketHandler) BroadcastToRoom(c *gin.Context) {
	roomID := c.Param("id")
	if roomID == "" {
		c.JSON(400, gin.H{"error": "Room ID required"})
		return
	}

	var request struct {
		Message string `json:"message" binding:"required"`
		Type    string `json:"type"`
	}

	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(400, gin.H{"error": "Invalid request format"})
		return
	}

	msgType := request.Type
	if msgType == "" {
		msgType = "admin_message"
	}

	// Create admin message
	adminMsg := WebSocketMessage{
		Type:   msgType,
		RoomID: roomID,
		Data: map[string]interface{}{
			"message": request.Message,
			"sender":  "system",
		},
	}

	// Marshal and broadcast
	if data, err := adminMsg.Marshal(); err == nil {
		h.hub.BroadcastMessage(roomID, data)
		
		c.JSON(200, gin.H{
			"message": "Message broadcasted to room",
			"room_id": roomID,
		})
	} else {
		log.Printf("Failed to marshal admin message: %v", err)
		c.JSON(500, gin.H{"error": "Failed to broadcast message"})
	}
}

// GetHub returns the WebSocket hub (for use by other handlers)
func (h *WebSocketHandler) GetHub() *WebSocketHub {
	return h.hub
}

// Marshal marshals a WebSocketMessage to JSON bytes
func (msg *WebSocketMessage) Marshal() ([]byte, error) {
	return json.Marshal(msg)
}