# Hyperlocal Chat App

A real-time, location-based, ephemeral chat application built with Go and MongoDB.

## Features

- Anonymous, registration-free access
- Location-based chat rooms
- Real-time messaging via WebSockets
- Ephemeral rooms with automatic expiration
- QR code sharing for easy room joining

## Project Structure

```
hyperlocal-chat-app/
├── config/          # Configuration management
├── handlers/        # HTTP and WebSocket handlers
├── middleware/      # Middleware functions
├── models/          # Data models and structures
├── repository/      # Data access layer
├── services/        # Business logic services
├── utils/           # Utility functions and helpers
├── main.go          # Application entry point
├── .env.example     # Environment variables template
└── README.md        # Project documentation
```

## Dependencies

- **Gin**: HTTP web framework
- **MongoDB Driver**: Database connectivity
- **Gorilla WebSocket**: Real-time communication
- **GoDotEnv**: Environment variable management
- **go-qrcode**: QR code generation

## Setup

1. Clone the repository
2. Copy `.env.example` to `.env` and configure your settings
3. Install dependencies: `go mod tidy`
4. Run the application: `go run main.go`

## Configuration

The application uses environment variables for configuration:

- `PORT`: Server port (default: 8080)
- `HOST`: Server host (default: localhost)
- `MONGODB_URI`: MongoDB connection string (default: mongodb://localhost:27017)
- `DATABASE_NAME`: Database name (default: hyperlocal_chat)

## Development Status

This project is currently in development. The basic project structure and dependencies have been set up.

## Requirements

- Go 1.24.3 or later
- MongoDB 4.4 or later