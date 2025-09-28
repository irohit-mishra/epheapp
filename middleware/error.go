package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"hyperlocal-chat-app/models"
	"hyperlocal-chat-app/utils"
)

// ErrorHandler middleware handles panics and errors with comprehensive logging
func ErrorHandler() gin.HandlerFunc {
	return gin.CustomRecovery(func(c *gin.Context, recovered interface{}) {
		correlationID := utils.GetCorrelationID(c)
		utils.LogPanic(correlationID, recovered)

		var appErr *utils.AppError

		switch err := recovered.(type) {
		case *utils.AppError:
			// Handle our custom AppError
			appErr = err.WithCorrelationID(correlationID)
		case *models.ValidationError:
			// Handle legacy validation errors
			appErr = utils.NewValidationError(err.Field, err.Message).WithCorrelationID(correlationID)
		case error:
			// Handle generic errors
			appErr = utils.NewInternalError(err.Error()).WithCorrelationID(correlationID)
		case string:
			// Handle string panics
			appErr = utils.NewInternalError(err).WithCorrelationID(correlationID)
		default:
			// Handle unknown panic types
			appErr = utils.NewInternalError("An unexpected error occurred").WithCorrelationID(correlationID)
		}

		utils.LogAppError(appErr)
		c.JSON(appErr.HTTPStatus, appErr)
		c.Abort()
	})
}

// HandleError is a utility function to handle errors in handlers
func HandleError(c *gin.Context, err error) {
	correlationID := utils.GetCorrelationID(c)

	var appErr *utils.AppError
	
	switch e := err.(type) {
	case *utils.AppError:
		appErr = e.WithCorrelationID(correlationID)
	case *models.ValidationError:
		appErr = utils.NewValidationError(e.Field, e.Message).WithCorrelationID(correlationID)
	default:
		appErr = utils.NewInternalError(e.Error()).WithCorrelationID(correlationID)
	}

	utils.LogAppError(appErr)
	c.JSON(appErr.HTTPStatus, appErr)
}

// CORS middleware handles Cross-Origin Resource Sharing
func CORS() gin.HandlerFunc {
	return func(c *gin.Context) {
		origin := c.GetHeader("Origin")
		
		// In production, you should configure allowed origins properly
		// For development, we allow all origins
		if origin != "" {
			c.Header("Access-Control-Allow-Origin", origin)
		} else {
			c.Header("Access-Control-Allow-Origin", "*")
		}
		
		c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Origin, Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization, X-Session-ID, X-Correlation-ID")
		c.Header("Access-Control-Expose-Headers", "Content-Length, X-Correlation-ID")
		c.Header("Access-Control-Allow-Credentials", "true")
		c.Header("Access-Control-Max-Age", "86400") // 24 hours

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}

		c.Next()
	}
}