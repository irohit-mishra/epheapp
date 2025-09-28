package handlers

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
	"hyperlocal-chat-app/models"
	"hyperlocal-chat-app/services"
)

// WebSocketMessage represents a message sent over WebSocket
type WebSocketMessage struct {
	Type    string      `json:"type"`
	Data    interface{} `json:"data"`
	RoomID  string      `json:"room_id,omitempty"`
	UserID  string      `json:"user_id,omitempty"`
}

// MessageType constants for different WebSocket message types
const (
	MessageTypeChat         = "chat"
	MessageTypeJoin         = "join"
	MessageTypeLeave        = "leave"
	MessageTypeRoomState    = "room_state"
	MessageTypeError        = "error"
	MessageTypeHeartbeat    = "heartbeat"
	MessageTypeHistory      = "history"
	MessageTypeParticipants = "participants"
)

// Client represents a WebSocket client connection
type Client struct {
	hub        *WebSocketHub
	conn       *websocket.Conn
	send       chan []byte
	userID     string
	username   string
	sessionID  string
	roomID     string
	mu         sync.RWMutex
	lastPong   time.Time
}

// WebSocketHub manages WebSocket connections and message broadcasting
type WebSocketHub struct {
	// Registered clients by user ID
	clients map[string]*Client

	// Clients organized by room ID
	rooms map[string]map[string]*Client

	// Channel for registering clients
	register chan *Client

	// Channel for unregistering clients
	unregister chan *Client

	// Channel for broadcasting messages to rooms
	broadcast chan BroadcastMessage

	// Services
	userService    services.UserService
	roomService    services.RoomServiceInterface
	messageService services.MessageServiceInterface

	// Mutex for thread-safe operations
	mu sync.RWMutex

	// WebSocket upgrader
	upgrader websocket.Upgrader
}

// BroadcastMessage represents a message to be broadcasted to a room
type BroadcastMessage struct {
	RoomID  string
	Message []byte
	Sender  *Client // Optional: exclude sender from broadcast
}

// NewWebSocketHub creates a new WebSocket hub
func NewWebSocketHub(userService services.UserService, roomService services.RoomServiceInterface, messageService services.MessageServiceInterface) *WebSocketHub {
	return &WebSocketHub{
		clients:        make(map[string]*Client),
		rooms:          make(map[string]map[string]*Client),
		register:       make(chan *Client),
		unregister:     make(chan *Client),
		broadcast:      make(chan BroadcastMessage),
		userService:    userService,
		roomService:    roomService,
		messageService: messageService,
		upgrader: websocket.Upgrader{
			ReadBufferSize:  1024,
			WriteBufferSize: 1024,
			CheckOrigin: func(r *http.Request) bool {
				// In production, implement proper origin checking
				return true
			},
		},
	}
}

// Run starts the WebSocket hub
func (h *WebSocketHub) Run() {
	for {
		select {
		case client := <-h.register:
			h.registerClient(client)

		case client := <-h.unregister:
			h.unregisterClient(client)

		case message := <-h.broadcast:
			h.broadcastToRoom(message)
		}
	}
}

// HandleWebSocket handles WebSocket connection upgrades
func (h *WebSocketHub) HandleWebSocket(c *gin.Context) {
	// Extract session ID from query parameters or headers
	sessionID := c.Query("session_id")
	if sessionID == "" {
		sessionID = c.GetHeader("X-Session-ID")
	}
	if sessionID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Session ID required"})
		return
	}

	// Validate session
	user, err := h.userService.ValidateSession(sessionID)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid session"})
		return
	}

	// Upgrade HTTP connection to WebSocket
	conn, err := h.upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		log.Printf("WebSocket upgrade failed: %v", err)
		return
	}

	// Create client
	client := &Client{
		hub:       h,
		conn:      conn,
		send:      make(chan []byte, 256),
		userID:    user.ID.Hex(),
		username:  user.Username,
		sessionID: sessionID,
		lastPong:  time.Now(),
	}

	// Register client
	h.register <- client

	// Start goroutines for reading and writing
	go client.writePump()
	go client.readPump()
}

// registerClient registers a new client
func (h *WebSocketHub) registerClient(client *Client) {
	h.mu.Lock()
	defer h.mu.Unlock()

	// Close existing connection if user is already connected
	if existingClient, exists := h.clients[client.userID]; exists {
		close(existingClient.send)
		delete(h.clients, client.userID)
	}

	// Register new client
	h.clients[client.userID] = client

	log.Printf("Client registered: %s (%s)", client.username, client.userID)

	// Send welcome message
	welcomeMsg := WebSocketMessage{
		Type: "welcome",
		Data: map[string]interface{}{
			"message":  "Connected to hyperlocal chat",
			"user_id":  client.userID,
			"username": client.username,
		},
	}

	if data, err := json.Marshal(welcomeMsg); err == nil {
		select {
		case client.send <- data:
		default:
			close(client.send)
			delete(h.clients, client.userID)
		}
	}
}

// unregisterClient unregisters a client
func (h *WebSocketHub) unregisterClient(client *Client) {
	h.mu.Lock()
	defer h.mu.Unlock()

	if _, exists := h.clients[client.userID]; exists {
		// Remove from general clients map
		delete(h.clients, client.userID)

		// Remove from room if client is in one
		if client.roomID != "" {
			h.removeClientFromRoom(client)
		}

		// Close send channel
		close(client.send)

		log.Printf("Client unregistered: %s (%s)", client.username, client.userID)
	}
}

// JoinRoom adds a client to a room
func (h *WebSocketHub) JoinRoom(client *Client, roomID string) error {
	h.mu.Lock()

	// Validate that room exists and user can join
	room, err := h.roomService.GetRoom(roomID)
	if err != nil {
		h.mu.Unlock()
		return err
	}

	if room == nil {
		h.mu.Unlock()
		return models.NewValidationError("room_id", "Room not found")
	}

	// Remove client from current room if in one
	if client.roomID != "" {
		h.removeClientFromRoom(client)
	}

	// Add client to new room
	if h.rooms[roomID] == nil {
		h.rooms[roomID] = make(map[string]*Client)
	}

	h.rooms[roomID][client.userID] = client
	client.roomID = roomID

	log.Printf("Client %s joined room %s", client.username, roomID)

	// Broadcast join message to room
	joinMsg := WebSocketMessage{
		Type:   MessageTypeJoin,
		RoomID: roomID,
		UserID: client.userID,
		Data: map[string]interface{}{
			"username": client.username,
			"user_id":  client.userID,
			"message":  client.username + " joined the room",
			"timestamp": time.Now().Unix(),
		},
	}

	if data, err := json.Marshal(joinMsg); err == nil {
		h.broadcast <- BroadcastMessage{
			RoomID:  roomID,
			Message: data,
			Sender:  client, // Exclude sender from broadcast
		}
	}

	// Release the lock before sending messages to avoid deadlock
	h.mu.Unlock()

	// Send room state to the joining client
	h.sendRoomState(client, roomID)

	// Send message history to the joining client
	h.sendMessageHistory(client, roomID)

	// Broadcast updated participant list to all room members
	h.broadcastParticipantUpdate(roomID)

	return nil
}

// LeaveRoom removes a client from a room
func (h *WebSocketHub) LeaveRoom(client *Client) {
	h.mu.Lock()

	if client.roomID == "" {
		h.mu.Unlock()
		return
	}

	roomID := client.roomID
	h.removeClientFromRoom(client)

	log.Printf("Client %s left room %s", client.username, roomID)

	// Release lock before broadcasting to avoid deadlock
	h.mu.Unlock()

	// Broadcast leave message to room
	leaveMsg := WebSocketMessage{
		Type:   MessageTypeLeave,
		RoomID: roomID,
		UserID: client.userID,
		Data: map[string]interface{}{
			"username": client.username,
			"user_id":  client.userID,
			"message":  client.username + " left the room",
			"timestamp": time.Now().Unix(),
		},
	}

	if data, err := json.Marshal(leaveMsg); err == nil {
		h.broadcast <- BroadcastMessage{
			RoomID:  roomID,
			Message: data,
		}
	}

	// Broadcast updated participant list to remaining room members
	h.broadcastParticipantUpdate(roomID)
}

// removeClientFromRoom removes a client from their current room (internal method)
func (h *WebSocketHub) removeClientFromRoom(client *Client) {
	if client.roomID == "" {
		return
	}

	if roomClients, exists := h.rooms[client.roomID]; exists {
		delete(roomClients, client.userID)

		// Clean up empty room
		if len(roomClients) == 0 {
			delete(h.rooms, client.roomID)
		}
	}

	client.roomID = ""
}

// broadcastToRoom broadcasts a message to all clients in a room
func (h *WebSocketHub) broadcastToRoom(message BroadcastMessage) {
	h.mu.RLock()
	roomClients, exists := h.rooms[message.RoomID]
	h.mu.RUnlock()

	if !exists {
		return
	}

	for userID, client := range roomClients {
		// Skip sender if specified
		if message.Sender != nil && userID == message.Sender.userID {
			continue
		}

		select {
		case client.send <- message.Message:
		default:
			// Client's send channel is full, remove client
			h.unregister <- client
		}
	}
}

// sendRoomState sends current room state to a client
func (h *WebSocketHub) sendRoomState(client *Client, roomID string) {
	// Get room information from service
	room, err := h.roomService.GetRoom(roomID)
	if err != nil {
		log.Printf("Failed to get room %s for state update: %v", roomID, err)
		return
	}

	if room == nil {
		log.Printf("Room %s not found for state update", roomID)
		return
	}

	// Get current participants (this method should be called without holding locks)
	participants := h.getRoomParticipantsUnsafe(roomID)

	stateMsg := WebSocketMessage{
		Type:   MessageTypeRoomState,
		RoomID: roomID,
		Data: map[string]interface{}{
			"participants":     participants,
			"room_id":          roomID,
			"room_name":        room.Name,
			"room_description": room.Description,
			"room_mode":        room.Mode,
			"participant_count": len(participants),
			"expires_at":       room.ExpiresAt.Unix(),
			"is_active":        room.IsActive,
		},
	}

	if data, err := json.Marshal(stateMsg); err == nil {
		select {
		case client.send <- data:
		default:
			// Client disconnected
		}
	}
}

// getRoomParticipants returns a list of participants in a room
func (h *WebSocketHub) getRoomParticipants(roomID string) []map[string]interface{} {
	h.mu.RLock()
	defer h.mu.RUnlock()

	return h.getRoomParticipantsUnsafe(roomID)
}

// getRoomParticipantsUnsafe returns a list of participants in a room without locking
// This should only be called when the caller already holds a lock
func (h *WebSocketHub) getRoomParticipantsUnsafe(roomID string) []map[string]interface{} {
	roomClients, exists := h.rooms[roomID]
	if !exists {
		return []map[string]interface{}{}
	}

	participants := make([]map[string]interface{}, 0, len(roomClients))
	for _, client := range roomClients {
		participants = append(participants, map[string]interface{}{
			"user_id":  client.userID,
			"username": client.username,
		})
	}

	return participants
}

// BroadcastMessage broadcasts a message to a specific room
func (h *WebSocketHub) BroadcastMessage(roomID string, message []byte) {
	h.broadcast <- BroadcastMessage{
		RoomID:  roomID,
		Message: message,
	}
}

// GetRoomClients returns the number of clients in a room
func (h *WebSocketHub) GetRoomClients(roomID string) int {
	h.mu.RLock()
	defer h.mu.RUnlock()

	if roomClients, exists := h.rooms[roomID]; exists {
		return len(roomClients)
	}
	return 0
}

// GetClient returns a client by user ID
func (h *WebSocketHub) GetClient(userID string) *Client {
	h.mu.RLock()
	defer h.mu.RUnlock()

	return h.clients[userID]
}

// sendMessageHistory sends recent message history to a client joining a room
func (h *WebSocketHub) sendMessageHistory(client *Client, roomID string) {
	if h.messageService == nil {
		return
	}

	ctx := context.Background()
	
	// Get recent messages using the specialized method for joiners (last 50)
	messages, err := h.messageService.GetMessageHistoryForJoiner(ctx, roomID, client.sessionID, 50)
	if err != nil {
		log.Printf("Failed to get message history for room %s, user %s: %v", roomID, client.username, err)
		// Send error message to client
		h.sendHistoryError(client, roomID, err.Error())
		return
	}

	if len(messages) == 0 {
		// Send empty history message to indicate no messages
		historyMsg := WebSocketMessage{
			Type:   MessageTypeHistory,
			RoomID: roomID,
			Data: map[string]interface{}{
				"messages": []map[string]interface{}{},
				"count":    0,
			},
		}

		if data, err := json.Marshal(historyMsg); err == nil {
			select {
			case client.send <- data:
			default:
				// Client disconnected
			}
		}
		return
	}

	// Convert messages to WebSocket format
	messageData := make([]map[string]interface{}, len(messages))
	for i, msg := range messages {
		messageData[i] = map[string]interface{}{
			"message_id": msg.ID.Hex(),
			"content":    msg.Content,
			"username":   msg.Username,
			"user_id":    msg.UserID,
			"timestamp":  msg.Timestamp.Unix(),
		}
	}

	// Send history message
	historyMsg := WebSocketMessage{
		Type:   MessageTypeHistory,
		RoomID: roomID,
		Data: map[string]interface{}{
			"messages": messageData,
			"count":    len(messages),
		},
	}

	if data, err := json.Marshal(historyMsg); err == nil {
		select {
		case client.send <- data:
		default:
			// Client disconnected
		}
	} else {
		log.Printf("Failed to marshal message history: %v", err)
	}
}

// broadcastParticipantUpdate broadcasts updated participant list to all room members
func (h *WebSocketHub) broadcastParticipantUpdate(roomID string) {
	h.mu.RLock()
	roomClients, exists := h.rooms[roomID]
	if !exists || len(roomClients) == 0 {
		h.mu.RUnlock()
		return
	}

	// Get current participants
	participants := h.getRoomParticipantsUnsafe(roomID)
	h.mu.RUnlock()

	// Create participant update message
	participantMsg := WebSocketMessage{
		Type:   MessageTypeParticipants,
		RoomID: roomID,
		Data: map[string]interface{}{
			"participants":     participants,
			"participant_count": len(participants),
			"timestamp":        time.Now().Unix(),
		},
	}

	if data, err := json.Marshal(participantMsg); err == nil {
		h.broadcast <- BroadcastMessage{
			RoomID:  roomID,
			Message: data,
		}
	} else {
		log.Printf("Failed to marshal participant update: %v", err)
	}
}

// SendRoomStateUpdate sends room state update to all participants (for external triggers)
func (h *WebSocketHub) SendRoomStateUpdate(roomID string) {
	h.mu.RLock()
	roomClients, exists := h.rooms[roomID]
	if !exists || len(roomClients) == 0 {
		h.mu.RUnlock()
		return
	}
	h.mu.RUnlock()

	// Get room information
	room, err := h.roomService.GetRoom(roomID)
	if err != nil {
		log.Printf("Failed to get room %s for state update: %v", roomID, err)
		return
	}

	if room == nil {
		log.Printf("Room %s not found for state update", roomID)
		return
	}

	// Get current participants
	participants := h.getRoomParticipants(roomID)

	// Create room state update message
	stateMsg := WebSocketMessage{
		Type:   MessageTypeRoomState,
		RoomID: roomID,
		Data: map[string]interface{}{
			"participants":     participants,
			"room_id":          roomID,
			"room_name":        room.Name,
			"room_description": room.Description,
			"room_mode":        room.Mode,
			"participant_count": len(participants),
			"expires_at":       room.ExpiresAt.Unix(),
			"is_active":        room.IsActive,
			"timestamp":        time.Now().Unix(),
		},
	}

	if data, err := json.Marshal(stateMsg); err == nil {
		h.broadcast <- BroadcastMessage{
			RoomID:  roomID,
			Message: data,
		}
	} else {
		log.Printf("Failed to marshal room state update: %v", err)
	}
}

// sendHistoryError sends an error message when message history cannot be retrieved
func (h *WebSocketHub) sendHistoryError(client *Client, roomID, errorMsg string) {
	errorHistoryMsg := WebSocketMessage{
		Type:   MessageTypeError,
		RoomID: roomID,
		Data: map[string]interface{}{
			"error":     "Failed to load message history: " + errorMsg,
			"context":   "message_history",
			"timestamp": time.Now().Unix(),
		},
	}

	if data, err := json.Marshal(errorHistoryMsg); err == nil {
		select {
		case client.send <- data:
		default:
			// Client disconnected
		}
	}
}

// NotifyRoomExpiration notifies all participants when a room expires
func (h *WebSocketHub) NotifyRoomExpiration(roomID string) {
	h.mu.RLock()
	roomClients, exists := h.rooms[roomID]
	if !exists || len(roomClients) == 0 {
		h.mu.RUnlock()
		return
	}
	h.mu.RUnlock()

	// Create room expiration message
	expirationMsg := WebSocketMessage{
		Type:   "room_expired",
		RoomID: roomID,
		Data: map[string]interface{}{
			"message":   "This room has expired and will be closed",
			"room_id":   roomID,
			"timestamp": time.Now().Unix(),
		},
	}

	if data, err := json.Marshal(expirationMsg); err == nil {
		h.broadcast <- BroadcastMessage{
			RoomID:  roomID,
			Message: data,
		}
	} else {
		log.Printf("Failed to marshal room expiration message: %v", err)
	}

	// Disconnect all clients from the room after a brief delay
	go func() {
		time.Sleep(5 * time.Second) // Give clients time to see the message
		h.DisconnectRoomClients(roomID)
	}()
}

// DisconnectRoomClients disconnects all clients from a specific room
func (h *WebSocketHub) DisconnectRoomClients(roomID string) {
	h.mu.Lock()
	defer h.mu.Unlock()

	roomClients, exists := h.rooms[roomID]
	if !exists {
		return
	}

	// Disconnect all clients in the room
	for userID, client := range roomClients {
		// Remove client from room
		client.roomID = ""
		
		// Send disconnection message
		disconnectMsg := WebSocketMessage{
			Type: "room_closed",
			Data: map[string]interface{}{
				"message":   "You have been disconnected because the room has expired",
				"room_id":   roomID,
				"timestamp": time.Now().Unix(),
			},
		}

		if data, err := json.Marshal(disconnectMsg); err == nil {
			select {
			case client.send <- data:
			default:
				// Client already disconnected
			}
		}

		log.Printf("Disconnected client %s (%s) from expired room %s", client.username, userID, roomID)
	}

	// Clean up the room
	delete(h.rooms, roomID)
	log.Printf("Cleaned up expired room %s with %d clients", roomID, len(roomClients))
}

// SendRoomStateUpdateToClient sends room state update to a specific client
func (h *WebSocketHub) SendRoomStateUpdateToClient(userID, roomID string) {
	h.mu.RLock()
	client, exists := h.clients[userID]
	h.mu.RUnlock()

	if !exists || client.roomID != roomID {
		return
	}

	// Send room state to the specific client
	h.sendRoomState(client, roomID)
}

// GetRoomClientCount returns the number of active clients in a room (thread-safe)
func (h *WebSocketHub) GetRoomClientCount(roomID string) int {
	h.mu.RLock()
	defer h.mu.RUnlock()

	if roomClients, exists := h.rooms[roomID]; exists {
		return len(roomClients)
	}
	return 0
}

// IsClientInRoom checks if a specific client is in a room
func (h *WebSocketHub) IsClientInRoom(userID, roomID string) bool {
	h.mu.RLock()
	defer h.mu.RUnlock()

	if roomClients, exists := h.rooms[roomID]; exists {
		_, clientExists := roomClients[userID]
		return clientExists
	}
	return false
}