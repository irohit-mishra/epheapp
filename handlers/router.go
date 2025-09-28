package handlers

import (
	"github.com/gin-gonic/gin"
	"hyperlocal-chat-app/middleware"
	"hyperlocal-chat-app/services"
)

// Router holds all the handlers and middleware
type Router struct {
	userHandler      *UserHandler
	roomHandler      *RoomHandler
	websocketHandler *WebSocketHandler
	authMiddleware   *middleware.AuthMiddleware
	roomMiddleware   *middleware.RoomMiddleware
}

// NewRouter creates a new router with all handlers
func NewRouter(userService services.UserService, roomService services.RoomServiceInterface, messageService services.MessageServiceInterface) *Router {
	return &Router{
		userHandler:      NewUserHandler(userService),
		roomHandler:      NewRoomHandler(roomService),
		websocketHandler: NewWebSocketHandler(userService, roomService, messageService),
		authMiddleware:   middleware.NewAuthMiddleware(userService),
		roomMiddleware:   middleware.NewRoomMiddleware(roomService),
	}
}

// SetupRoutes configures all the routes for the application
func (r *Router) SetupRoutes() *gin.Engine {
	// Create Gin router
	router := gin.New()

	// Add global middleware
	router.Use(gin.Logger())
	router.Use(middleware.ErrorHandler())
	router.Use(middleware.CORS())
	router.Use(middleware.SecurityHeaders())
	router.Use(middleware.RateLimit(middleware.APIRateLimit))

	// Health check endpoint
	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status": "healthy",
			"service": "hyperlocal-chat-app",
		})
	})

	// API routes
	api := router.Group("/api")
	{
		// User routes
		users := api.Group("/users")
		{
			// Public routes (no authentication required)
			users.POST("", r.userHandler.CreateUser)

			// Protected routes (authentication required)
			users.PUT("/location", r.authMiddleware.SessionRequired(), r.userHandler.UpdateLocation)
			users.GET("/me", r.authMiddleware.SessionRequired(), r.userHandler.GetMe)
		}

		// Room routes
		rooms := api.Group("/rooms")
		{
			// Public routes (no authentication required)
			rooms.GET("/nearby", r.roomHandler.GetNearbyRooms)

			// Protected routes (authentication required)
			rooms.POST("", r.authMiddleware.SessionRequired(), r.roomHandler.CreateRoom)
			rooms.POST("/join", r.authMiddleware.SessionRequired(), r.roomHandler.JoinRoom)
			rooms.GET("/recent", r.authMiddleware.SessionRequired(), r.roomHandler.GetRecentRooms)

			// Room-specific routes with validation middleware
			rooms.GET("/:id", r.roomMiddleware.ValidateRoomExists(), r.roomMiddleware.ValidateRoomActive(), r.roomHandler.GetRoom)
			rooms.DELETE("/:id/leave", 
				r.authMiddleware.SessionRequired(), 
				r.roomMiddleware.ValidateRoomExists(), 
				r.roomMiddleware.ValidateRoomActive(), 
				r.roomMiddleware.ValidateRoomParticipant(), 
				r.roomHandler.LeaveRoom)
		}

		// WebSocket routes
		ws := api.Group("/ws")
		{
			// WebSocket connection endpoint with proper upgrade handling
			ws.GET("/connect", r.websocketHandler.HandleConnection)
			
			// WebSocket management endpoints (for monitoring/admin)
			ws.GET("/stats", r.websocketHandler.GetConnectionStats)
			ws.GET("/rooms/:id/stats", r.websocketHandler.GetRoomStats)
			
			// Admin endpoints (in production, these should be protected)
			ws.POST("/rooms/:id/broadcast", r.websocketHandler.BroadcastToRoom)
			ws.DELETE("/users/:user_id/disconnect", r.websocketHandler.DisconnectUser)
		}
	}

	return router
}

// GetWebSocketHandler returns the WebSocket handler for external access
func (r *Router) GetWebSocketHandler() *WebSocketHandler {
	return r.websocketHandler
}