package handlers

import (
	"context"
	"encoding/json"
	"log"
	"time"

	"github.com/gorilla/websocket"
	"hyperlocal-chat-app/models"
)

const (
	// Time allowed to write a message to the peer
	writeWait = 10 * time.Second

	// Time allowed to read the next pong message from the peer
	pongWait = 60 * time.Second

	// Send pings to peer with this period. Must be less than pongWait
	pingPeriod = (pongWait * 9) / 10

	// Maximum message size allowed from peer
	maxMessageSize = 512
)

// IncomingMessage represents a message received from a WebSocket client
type IncomingMessage struct {
	Type    string          `json:"type"`
	Data    json.RawMessage `json:"data"`
	RoomID  string          `json:"room_id,omitempty"`
}

// ChatMessageData represents the data for a chat message
type ChatMessageData struct {
	Content string `json:"content"`
}

// JoinRoomData represents the data for joining a room
type JoinRoomData struct {
	RoomID string `json:"room_id"`
}

// readPump pumps messages from the WebSocket connection to the hub
func (c *Client) readPump() {
	defer func() {
		c.hub.unregister <- c
		c.conn.Close()
	}()

	// Set read deadline and message size limit
	c.conn.SetReadLimit(maxMessageSize)
	c.conn.SetReadDeadline(time.Now().Add(pongWait))
	c.conn.SetPongHandler(func(string) error {
		c.mu.Lock()
		c.lastPong = time.Now()
		c.mu.Unlock()
		c.conn.SetReadDeadline(time.Now().Add(pongWait))
		return nil
	})

	for {
		// Read message from WebSocket
		_, messageBytes, err := c.conn.ReadMessage()
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				log.Printf("WebSocket error for user %s: %v", c.username, err)
			}
			break
		}

		// Parse incoming message
		var incomingMsg IncomingMessage
		if err := json.Unmarshal(messageBytes, &incomingMsg); err != nil {
			log.Printf("Failed to parse message from user %s: %v", c.username, err)
			c.sendError("Invalid message format")
			continue
		}

		// Handle message based on type
		c.handleMessage(incomingMsg)
	}
}

// writePump pumps messages from the hub to the WebSocket connection
func (c *Client) writePump() {
	ticker := time.NewTicker(pingPeriod)
	defer func() {
		ticker.Stop()
		c.conn.Close()
	}()

	for {
		select {
		case message, ok := <-c.send:
			c.conn.SetWriteDeadline(time.Now().Add(writeWait))
			if !ok {
				// The hub closed the channel
				c.conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}

			if err := c.conn.WriteMessage(websocket.TextMessage, message); err != nil {
				return
			}

		case <-ticker.C:
			c.conn.SetWriteDeadline(time.Now().Add(writeWait))
			if err := c.conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}
}

// handleMessage processes incoming WebSocket messages
func (c *Client) handleMessage(msg IncomingMessage) {
	switch msg.Type {
	case MessageTypeChat:
		c.handleChatMessage(msg)
	case MessageTypeJoin:
		c.handleJoinRoom(msg)
	case MessageTypeLeave:
		c.handleLeaveRoom(msg)
	case MessageTypeHeartbeat:
		c.handleHeartbeat(msg)
	default:
		log.Printf("Unknown message type from user %s: %s", c.username, msg.Type)
		c.sendError("Unknown message type")
	}
}

// handleChatMessage processes chat messages
func (c *Client) handleChatMessage(msg IncomingMessage) {
	// Check if user is in a room
	if c.roomID == "" {
		c.sendError("Must join a room before sending messages")
		return
	}

	// Parse chat message data
	var chatData ChatMessageData
	if err := json.Unmarshal(msg.Data, &chatData); err != nil {
		log.Printf("Failed to parse chat message from user %s: %v", c.username, err)
		c.sendError("Invalid chat message format")
		return
	}

	// Validate message content
	if len(chatData.Content) == 0 {
		c.sendError("Message content cannot be empty")
		return
	}

	if len(chatData.Content) > 1000 {
		c.sendError("Message content too long (max 1000 characters)")
		return
	}

	// Get room to check permissions
	room, err := c.hub.roomService.GetRoom(c.roomID)
	if err != nil {
		log.Printf("Failed to get room %s: %v", c.roomID, err)
		c.sendError("Room not found")
		return
	}

	// Check if room allows interactive messages
	if room.Mode == "read_only" {
		c.sendError("This room is read-only")
		return
	}

	// Save message to database if message service is available
	var savedMessage *models.Message
	if c.hub.messageService != nil {
		ctx := context.Background()
		savedMessage, err = c.hub.messageService.SaveMessage(ctx, c.roomID, c.userID, c.username, chatData.Content)
		if err != nil {
			log.Printf("Failed to save message to database: %v", err)
			c.sendError("Failed to save message")
			return
		}
	}

	// Create broadcast message with saved message data
	messageData := map[string]interface{}{
		"content":   chatData.Content,
		"username":  c.username,
		"user_id":   c.userID,
		"timestamp": time.Now().Unix(),
	}

	// Include message ID if saved successfully
	if savedMessage != nil {
		messageData["message_id"] = savedMessage.ID.Hex()
		messageData["timestamp"] = savedMessage.Timestamp.Unix()
	}

	// Create and broadcast chat message
	chatMsg := WebSocketMessage{
		Type:   MessageTypeChat,
		RoomID: c.roomID,
		UserID: c.userID,
		Data:   messageData,
	}

	if data, err := json.Marshal(chatMsg); err == nil {
		// Broadcast to room (including sender)
		c.hub.broadcast <- BroadcastMessage{
			RoomID:  c.roomID,
			Message: data,
		}
	} else {
		log.Printf("Failed to marshal chat message: %v", err)
		c.sendError("Failed to send message")
	}
}

// handleJoinRoom processes room join requests
func (c *Client) handleJoinRoom(msg IncomingMessage) {
	// Parse join room data
	var joinData JoinRoomData
	if err := json.Unmarshal(msg.Data, &joinData); err != nil {
		log.Printf("Failed to parse join room message from user %s: %v", c.username, err)
		c.sendError("Invalid join room format")
		return
	}

	// Validate room ID
	if joinData.RoomID == "" {
		c.sendError("Room ID cannot be empty")
		return
	}

	// Get user location for room joining validation
	user, err := c.hub.userService.GetUser(c.sessionID)
	if err != nil {
		log.Printf("Failed to get user %s: %v", c.sessionID, err)
		c.sendError("Failed to validate user")
		return
	}

	// Attempt to join room through room service (validates location, etc.)
	_, err = c.hub.roomService.JoinRoom(joinData.RoomID, c.sessionID, user.Location)
	if err != nil {
		log.Printf("Failed to join room %s for user %s: %v", joinData.RoomID, c.username, err)
		c.sendError("Failed to join room: " + err.Error())
		return
	}

	// Join room in WebSocket hub
	if err := c.hub.JoinRoom(c, joinData.RoomID); err != nil {
		log.Printf("Failed to join WebSocket room %s for user %s: %v", joinData.RoomID, c.username, err)
		c.sendError("Failed to join room")
		return
	}

	// Send success confirmation
	successMsg := WebSocketMessage{
		Type:   "join_success",
		RoomID: joinData.RoomID,
		Data: map[string]interface{}{
			"message": "Successfully joined room",
			"room_id": joinData.RoomID,
		},
	}

	if data, err := json.Marshal(successMsg); err == nil {
		select {
		case c.send <- data:
		default:
			// Client disconnected
		}
	}
}

// handleLeaveRoom processes room leave requests
func (c *Client) handleLeaveRoom(msg IncomingMessage) {
	if c.roomID == "" {
		c.sendError("Not currently in a room")
		return
	}

	roomID := c.roomID

	// Leave room through room service
	if err := c.hub.roomService.LeaveRoom(roomID, c.sessionID); err != nil {
		log.Printf("Failed to leave room %s for user %s: %v", roomID, c.username, err)
		// Continue with WebSocket leave even if service call fails
	}

	// Leave room in WebSocket hub
	c.hub.LeaveRoom(c)

	// Send success confirmation
	successMsg := WebSocketMessage{
		Type: "leave_success",
		Data: map[string]interface{}{
			"message": "Successfully left room",
			"room_id": roomID,
		},
	}

	if data, err := json.Marshal(successMsg); err == nil {
		select {
		case c.send <- data:
		default:
			// Client disconnected
		}
	}
}

// handleHeartbeat processes heartbeat messages
func (c *Client) handleHeartbeat(msg IncomingMessage) {
	// Update last activity
	if err := c.hub.userService.RefreshSession(c.sessionID); err != nil {
		log.Printf("Failed to refresh session for user %s: %v", c.username, err)
	}

	// Send heartbeat response
	heartbeatMsg := WebSocketMessage{
		Type: MessageTypeHeartbeat,
		Data: map[string]interface{}{
			"timestamp": time.Now().Unix(),
		},
	}

	if data, err := json.Marshal(heartbeatMsg); err == nil {
		select {
		case c.send <- data:
		default:
			// Client disconnected
		}
	}
}

// sendError sends an error message to the client
func (c *Client) sendError(message string) {
	errorMsg := WebSocketMessage{
		Type: MessageTypeError,
		Data: map[string]interface{}{
			"error":   message,
			"timestamp": time.Now().Unix(),
		},
	}

	if data, err := json.Marshal(errorMsg); err == nil {
		select {
		case c.send <- data:
		default:
			// Client disconnected
		}
	}
}

// SendMessage sends a message to the client
func (c *Client) SendMessage(msgType string, data interface{}) {
	msg := WebSocketMessage{
		Type: msgType,
		Data: data,
	}

	if msgData, err := json.Marshal(msg); err == nil {
		select {
		case c.send <- msgData:
		default:
			// Client disconnected
		}
	}
}

// IsConnected checks if the client is still connected
func (c *Client) IsConnected() bool {
	c.mu.RLock()
	defer c.mu.RUnlock()
	
	// Check if connection is still alive based on last pong
	return time.Since(c.lastPong) < pongWait*2
}

// GetRoomID returns the current room ID of the client
func (c *Client) GetRoomID() string {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.roomID
}

// GetUserInfo returns basic user information
func (c *Client) GetUserInfo() map[string]interface{} {
	c.mu.RLock()
	defer c.mu.RUnlock()
	
	return map[string]interface{}{
		"user_id":  c.userID,
		"username": c.username,
		"room_id":  c.roomID,
	}
}