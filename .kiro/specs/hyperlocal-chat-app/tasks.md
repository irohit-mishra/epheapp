# Implementation Plan

- [x] 1. Set up project structure and core dependencies
  - Initialize Go module with required dependencies (Gin, MongoDB driver, Gorilla WebSocket, etc.)
  - Create directory structure for models, services, handlers, and middleware
  - Set up configuration management for database and server settings
  - _Requirements: 9.1, 9.2_

- [x] 2. Implement core data models and database connection
  - [x] 2.1 Create MongoDB connection utilities and configuration
    - Write database connection manager with connection pooling
    - Implement database initialization with proper indexes
    - Create geospatial and TTL indexes for rooms and messages collections
    - _Requirements: 9.2, 9.4, 7.1, 7.2_

  - [x] 2.2 Define core data structures and models
    - Implement User, Room, Message, and GeoPoint structs with BSON tags
    - Create RoomMode enum and validation functions
    - Write model validation methods for all data structures
    - _Requirements: 1.1, 2.1, 2.2, 2.3, 2.4, 2.5, 6.4, 8.2_

- [x] 3. Implement user management service
  - [x] 3.1 Create user service with session management
    - Write username generation logic with uniqueness validation
    - Implement user creation and session management
    - Create user location update functionality
    - Write unit tests for user service operations
    - _Requirements: 1.1, 1.2, 1.3, 8.2_

  - [x] 3.2 Implement user repository layer
    - Create user CRUD operations with MongoDB
    - Implement session-based user lookup and validation
    - Write location update operations with geospatial data
    - Create unit tests for user repository operations
    - _Requirements: 1.1, 8.2, 8.5_

- [x] 4. Implement location service for geospatial operations
  - [x] 4.1 Create location calculation utilities
    - Implement distance calculation using Haversine formula
    - Write radius validation functions for room boundaries
    - Create geospatial coordinate validation
    - Write unit tests for distance calculations and validations
    - _Requirements: 8.4, 3.3, 4.1, 5.4_

  - [x] 4.2 Implement MongoDB geospatial queries
    - Write nearby rooms query using MongoDB geospatial operators
    - Implement location-based room filtering
    - Create efficient geospatial aggregation pipelines
    - Write integration tests for geospatial queries
    - _Requirements: 4.1, 4.2, 9.4_

- [x] 5. Implement room management service
  - [x] 5.1 Create room creation and management logic
    - Write room creation with 6-digit ID generation
    - Implement room parameter validation (radius, duration, mode)
    - Create QR code generation for room sharing
    - Write room expiration scheduling logic
    - _Requirements: 2.1, 2.2, 2.3, 2.4, 2.5, 2.6, 2.7_

  - [x] 5.2 Implement room joining and participant management
    - Write room joining logic with location and expiration validation
    - Implement participant tracking and management
    - Create room capacity and permission validation
    - Write unit tests for room joining workflows
    - _Requirements: 3.1, 3.2, 3.3, 3.4, 3.5_

  - [x] 5.3 Create room discovery functionality
    - Implement nearby rooms search with geospatial queries
    - Write recent rooms tracking for user sessions
    - Create room filtering and sorting logic
    - Write integration tests for room discovery features
    - _Requirements: 4.1, 4.2, 4.3, 4.4, 5.1, 5.2, 5.3_

- [x] 6. Implement REST API endpoints
  - [x] 6.1 Create user management API endpoints
    - Write POST /api/users endpoint for user creation
    - Implement PUT /api/users/location endpoint for location updates
    - Create GET /api/users/me endpoint for user info retrieval
    - Write middleware for session validation and user context
    - _Requirements: 1.1, 1.2, 8.1, 8.2_

  - [x] 6.2 Create room management API endpoints
    - Write POST /api/rooms endpoint for room creation
    - Implement POST /api/rooms/join endpoint for room joining
    - Create GET /api/rooms/nearby endpoint for room discovery
    - Write GET /api/rooms/recent endpoint for user's recent rooms
    - _Requirements: 2.1-2.8, 3.1-3.5, 4.1-4.4, 5.1-5.3_

  - [x] 6.3 Implement room information and management endpoints
    - Write GET /api/rooms/:id endpoint for room details
    - Create DELETE /api/rooms/:id/leave endpoint for leaving rooms
    - Implement room validation middleware for protected endpoints
    - Write API integration tests for all room endpoints
    - _Requirements: 3.5, 5.4, 7.3_

- [-] 7. Implement WebSocket messaging system
  - [x] 7.1 Create WebSocket hub and client management
    - Write WebSocket hub with client registration and broadcasting
    - Implement client connection handling and cleanup
    - Create room-based message routing and participant management
    - Write connection authentication using session validation
    - _Requirements: 6.1, 6.2, 6.3, 9.3_

  - [x] 7.2 Implement real-time message handling
    - Write message broadcasting logic for room participants
    - Implement message persistence to MongoDB
    - Create message validation and sanitization
    - Write WebSocket message protocol handlers
    - _Requirements: 6.3, 6.4, 6.2_

  - [x] 7.3 Create message history and room state management
    - Implement message history retrieval for new room joiners
    - Write participant list synchronization for room updates
    - Create room state broadcasting for joins/leaves
    - Write integration tests for WebSocket message flows
    - _Requirements: 6.4, 3.5, 7.3_

- [x] 8. Implement room expiration and cleanup system
  - [x] 8.1 Create automatic room expiration service
    - Write background service for monitoring room expiration
    - Implement room cleanup logic for expired rooms
    - Create participant notification system for room closure
    - Write scheduled cleanup for associated messages and data
    - _Requirements: 7.1, 7.2, 7.3, 7.4_

  - [x] 8.2 Implement TTL-based data cleanup
    - Configure MongoDB TTL indexes for automatic document expiration
    - Write cleanup verification and monitoring
    - Create graceful shutdown handling for active connections
    - Write tests for expiration and cleanup workflows
    - _Requirements: 7.4, 8.5_

- [x] 9. Implement error handling and middleware
  - [x] 9.1 Create comprehensive error handling system
    - Write custom error types and error response formatting
    - Implement error logging with correlation IDs
    - Create error recovery middleware for API endpoints
    - Write error handling for WebSocket connections
    - _Requirements: All requirements (cross-cutting concern)_

  - [x] 9.2 Implement security and validation middleware
    - Write input validation middleware for API endpoints
    - Implement rate limiting for API and WebSocket connections
    - Create CORS configuration for web client support
    - Write security headers middleware
    - _Requirements: 8.1, 8.5_

- [x] 10. Create application server and routing
  - [x] 10.1 Implement main server with routing configuration
    - Write main application server with Gin router setup
    - Configure API routes with proper middleware chain
    - Implement WebSocket upgrade handling and routing
    - Create graceful shutdown handling for server
    - _Requirements: 9.1, 9.3_

  - [x] 10.2 Add configuration and environment management
    - Write configuration loading from environment variables
    - Implement database connection configuration
    - Create server port and host configuration
    - Write configuration validation and defaults
    - _Requirements: 9.2_

- [x] 11. Write comprehensive tests and documentation
  - [x] 11.1 Create unit tests for all services and utilities
    - Write unit tests for user, room, and location services
    - Create mock implementations for testing dependencies
    - Implement test utilities for database operations
    - Write tests for geospatial calculations and validations
    - _Requirements: All requirements (testing coverage)_

  - [x] 11.2 Write integration tests for API and WebSocket flows
    - Create end-to-end tests for room creation and joining workflows
    - Write WebSocket integration tests for real-time messaging
    - Implement API integration tests with test database
    - Create performance tests for concurrent user scenarios
    - _Requirements: All requirements (integration testing)_