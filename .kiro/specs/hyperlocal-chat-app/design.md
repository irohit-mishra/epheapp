# Design Document

## Overview

The hyperlocal chat application is designed as a real-time, location-based communication platform built with Go backend and MongoDB. The system emphasizes anonymity, ephemerality, and local community engagement through geographically-bounded chat rooms. The architecture supports concurrent users, real-time messaging via WebSockets, and efficient geospatial queries for location-based features.

## Architecture

### High-Level Architecture

```mermaid
graph TB
    Client[Mobile/Web Client] --> LB[Load Balancer]
    LB --> API[Go REST API Server]
    LB --> WS[Go WebSocket Server]
    
    API --> Auth[Auth Middleware]
    API --> Room[Room Service]
    API --> User[User Service]
    API --> Location[Location Service]
    
    WS --> Hub[WebSocket Hub]
    Hub --> Room
    
    Room --> DB[(MongoDB)]
    User --> DB
    Location --> DB
    
    DB --> GeoIndex[Geospatial Index]
    DB --> TTL[TTL Collections]
```

### Core Components

1. **REST API Server**: Handles HTTP requests for room management, user operations, and room discovery
2. **WebSocket Server**: Manages real-time chat connections and message broadcasting
3. **MongoDB Database**: Stores room data, user sessions, and chat messages with geospatial indexing
4. **Location Service**: Handles geospatial calculations and proximity queries
5. **Room Management Service**: Manages room lifecycle, expiration, and participant tracking

## Components and Interfaces

### 1. User Management

```go
type User struct {
    ID          primitive.ObjectID `bson:"_id,omitempty" json:"id"`
    Username    string            `bson:"username" json:"username"`
    SessionID   string            `bson:"session_id" json:"session_id"`
    Location    GeoPoint          `bson:"location" json:"location"`
    CreatedAt   time.Time         `bson:"created_at" json:"created_at"`
    LastActive  time.Time         `bson:"last_active" json:"last_active"`
}

type UserService interface {
    GenerateUser(location GeoPoint) (*User, error)
    UpdateLocation(sessionID string, location GeoPoint) error
    GetUser(sessionID string) (*User, error)
}
```

### 2. Room Management

```go
type Room struct {
    ID           primitive.ObjectID `bson:"_id,omitempty" json:"id"`
    RoomID       string            `bson:"room_id" json:"room_id"` // 6-digit code
    Name         string            `bson:"name" json:"name"`
    Description  string            `bson:"description,omitempty" json:"description"`
    CreatorID    string            `bson:"creator_id" json:"creator_id"`
    Location     GeoPoint          `bson:"location" json:"location"`
    Radius       int               `bson:"radius" json:"radius"` // meters
    Duration     int               `bson:"duration" json:"duration"` // hours
    Mode         RoomMode          `bson:"mode" json:"mode"`
    QRCode       string            `bson:"qr_code" json:"qr_code"`
    Participants []string          `bson:"participants" json:"participants"`
    CreatedAt    time.Time         `bson:"created_at" json:"created_at"`
    ExpiresAt    time.Time         `bson:"expires_at" json:"expires_at"`
    IsActive     bool              `bson:"is_active" json:"is_active"`
}

type RoomMode string
const (
    Interactive RoomMode = "interactive"
    ReadOnly    RoomMode = "read_only"
)

type GeoPoint struct {
    Type        string    `bson:"type" json:"type"`
    Coordinates [2]float64 `bson:"coordinates" json:"coordinates"` // [longitude, latitude]
}

type RoomService interface {
    CreateRoom(req CreateRoomRequest) (*Room, error)
    JoinRoom(roomID, sessionID string, userLocation GeoPoint) error
    LeaveRoom(roomID, sessionID string) error
    GetNearbyRooms(location GeoPoint, radius int) ([]Room, error)
    GetRecentRooms(sessionID string) ([]Room, error)
    GetRoom(roomID string) (*Room, error)
    ExpireRoom(roomID string) error
}
```

### 3. Real-time Messaging

```go
type Message struct {
    ID        primitive.ObjectID `bson:"_id,omitempty" json:"id"`
    RoomID    string            `bson:"room_id" json:"room_id"`
    UserID    string            `bson:"user_id" json:"user_id"`
    Username  string            `bson:"username" json:"username"`
    Content   string            `bson:"content" json:"content"`
    Timestamp time.Time         `bson:"timestamp" json:"timestamp"`
}

type WebSocketHub struct {
    clients    map[string]*Client
    rooms      map[string]map[string]*Client
    broadcast  chan BroadcastMessage
    register   chan *Client
    unregister chan *Client
}

type Client struct {
    hub      *WebSocketHub
    conn     *websocket.Conn
    send     chan []byte
    userID   string
    roomID   string
}
```

### 4. Location Service

```go
type LocationService interface {
    CalculateDistance(point1, point2 GeoPoint) float64
    IsWithinRadius(userLocation, roomLocation GeoPoint, radius int) bool
    FindNearbyRooms(location GeoPoint, maxDistance int) ([]Room, error)
}
```

## Data Models

### MongoDB Collections

#### 1. Users Collection
```javascript
{
  _id: ObjectId,
  username: String,
  session_id: String,
  location: {
    type: "Point",
    coordinates: [longitude, latitude]
  },
  created_at: Date,
  last_active: Date
}
```

#### 2. Rooms Collection
```javascript
{
  _id: ObjectId,
  room_id: String, // 6-digit unique code
  name: String,
  description: String,
  creator_id: String,
  location: {
    type: "Point",
    coordinates: [longitude, latitude]
  },
  radius: Number,
  duration: Number,
  mode: String, // "interactive" or "read_only"
  qr_code: String,
  participants: [String],
  created_at: Date,
  expires_at: Date,
  is_active: Boolean
}
```

#### 3. Messages Collection
```javascript
{
  _id: ObjectId,
  room_id: String,
  user_id: String,
  username: String,
  content: String,
  timestamp: Date
}
```

#### 4. User Room History Collection
```javascript
{
  _id: ObjectId,
  user_id: String,
  room_id: String,
  joined_at: Date,
  last_active: Date
}
```

### Database Indexes

```javascript
// Geospatial index for location-based queries
db.rooms.createIndex({ "location": "2dsphere" })

// TTL index for automatic room expiration
db.rooms.createIndex({ "expires_at": 1 }, { expireAfterSeconds: 0 })

// TTL index for message cleanup (24 hours after room expiration)
db.messages.createIndex({ "timestamp": 1 }, { expireAfterSeconds: 172800 })

// Compound index for room queries
db.rooms.createIndex({ "is_active": 1, "expires_at": 1 })

// Index for room ID lookups
db.rooms.createIndex({ "room_id": 1 }, { unique: true })

// Index for user session lookups
db.users.createIndex({ "session_id": 1 }, { unique: true })
```

## Error Handling

### Error Types

```go
type AppError struct {
    Code    string `json:"code"`
    Message string `json:"message"`
    Details string `json:"details,omitempty"`
}

const (
    ErrRoomNotFound     = "ROOM_NOT_FOUND"
    ErrRoomExpired      = "ROOM_EXPIRED"
    ErrOutsideRadius    = "OUTSIDE_RADIUS"
    ErrRoomFull         = "ROOM_FULL"
    ErrInvalidLocation  = "INVALID_LOCATION"
    ErrPermissionDenied = "PERMISSION_DENIED"
    ErrInvalidRoomID    = "INVALID_ROOM_ID"
    ErrDatabaseError    = "DATABASE_ERROR"
    ErrWebSocketError   = "WEBSOCKET_ERROR"
)
```

### Error Handling Strategy

1. **Graceful Degradation**: Continue operation when non-critical services fail
2. **Retry Logic**: Implement exponential backoff for transient failures
3. **Circuit Breaker**: Prevent cascade failures in high-load scenarios
4. **Logging**: Comprehensive error logging with correlation IDs
5. **User Feedback**: Clear, actionable error messages for client applications

## Testing Strategy

### Unit Testing
- Service layer testing with mocked dependencies
- Database operation testing with test containers
- WebSocket connection handling testing
- Geospatial calculation validation
- Room lifecycle management testing

### Integration Testing
- End-to-end API testing
- WebSocket message flow testing
- Database integration testing
- Location service integration testing
- Room expiration workflow testing

### Performance Testing
- Concurrent user load testing
- WebSocket connection scaling
- Geospatial query performance
- Database indexing effectiveness
- Memory usage under load

### Test Data Management
- Use MongoDB test containers for isolated testing
- Generate realistic geospatial test data
- Mock external dependencies (QR code generation, etc.)
- Automated test data cleanup

## Security Considerations

### Data Privacy
- No persistent user identification beyond session
- Location data encryption in transit
- Automatic data cleanup after room expiration
- No message persistence beyond room lifetime

### Rate Limiting
- Message sending rate limits per user
- Room creation limits per session
- API endpoint rate limiting
- WebSocket connection limits

### Input Validation
- Sanitize all user inputs
- Validate geospatial coordinates
- Enforce room parameter limits
- Prevent injection attacks

## Scalability Considerations

### Horizontal Scaling
- Stateless API servers for easy scaling
- WebSocket server clustering with Redis pub/sub
- MongoDB replica sets for read scaling
- Load balancer configuration for WebSocket sticky sessions

### Performance Optimization
- Connection pooling for database operations
- Efficient geospatial indexing
- Message batching for high-frequency updates
- Caching frequently accessed room data

### Resource Management
- Automatic cleanup of expired resources
- Connection timeout management
- Memory-efficient WebSocket handling
- Database connection pooling