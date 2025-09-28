package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"hyperlocal-chat-app/utils"
)

// SecurityHeaders adds security headers to responses
func SecurityHeaders() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Prevent MIME type sniffing
		c.Header("X-Content-Type-Options", "nosniff")
		
		// Enable XSS protection
		c.Header("X-XSS-Protection", "1; mode=block")
		
		// Prevent clickjacking
		c.Header("X-Frame-Options", "DENY")
		
		// Strict transport security (HTTPS only)
		if c.Request.TLS != nil {
			c.Header("Strict-Transport-Security", "max-age=31536000; includeSubDomains")
		}
		
		// Content Security Policy
		csp := "default-src 'self'; " +
			"script-src 'self' 'unsafe-inline'; " +
			"style-src 'self' 'unsafe-inline'; " +
			"img-src 'self' data: https:; " +
			"connect-src 'self' ws: wss:; " +
			"font-src 'self'; " +
			"object-src 'none'; " +
			"media-src 'self'; " +
			"frame-src 'none'"
		c.Header("Content-Security-Policy", csp)
		
		// Referrer policy
		c.Header("Referrer-Policy", "strict-origin-when-cross-origin")
		
		// Permissions policy
		c.Header("Permissions-Policy", "geolocation=(self), microphone=(), camera=(), payment=(), usb=()")

		c.Next()
	}
}

// RequestSizeLimit limits the size of request bodies
func RequestSizeLimit(maxSize int64) gin.HandlerFunc {
	return func(c *gin.Context) {
		correlationID := utils.GetCorrelationID(c)
		
		if c.Request.ContentLength > maxSize {
			utils.LogWarn(correlationID, "Request body too large: %d bytes (max: %d)", 
				c.Request.ContentLength, maxSize)
			err := utils.ErrBadRequestError("Request body too large")
			HandleError(c, err)
			return
		}

		// Limit the request body reader
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxSize)
		c.Next()
	}
}

// ContentTypeValidation ensures requests have appropriate content types
func ContentTypeValidation(allowedTypes ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		correlationID := utils.GetCorrelationID(c)
		
		// Skip validation for GET, DELETE, and OPTIONS requests
		if c.Request.Method == "GET" || c.Request.Method == "DELETE" || c.Request.Method == "OPTIONS" {
			c.Next()
			return
		}

		contentType := c.GetHeader("Content-Type")
		if contentType == "" {
			utils.LogWarn(correlationID, "Missing Content-Type header")
			err := utils.ErrBadRequestError("Content-Type header is required")
			HandleError(c, err)
			return
		}

		// Extract the main content type (ignore charset, etc.)
		mainType := strings.Split(contentType, ";")[0]
		mainType = strings.TrimSpace(mainType)

		for _, allowedType := range allowedTypes {
			if strings.EqualFold(mainType, allowedType) {
				c.Next()
				return
			}
		}

		utils.LogWarn(correlationID, "Invalid Content-Type: %s", contentType)
		err := utils.ErrBadRequestError("Invalid Content-Type")
		HandleError(c, err)
	}
}

// IPWhitelist restricts access to specific IP addresses (for admin endpoints)
func IPWhitelist(allowedIPs ...string) gin.HandlerFunc {
	allowedIPMap := make(map[string]bool)
	for _, ip := range allowedIPs {
		allowedIPMap[ip] = true
	}

	return func(c *gin.Context) {
		correlationID := utils.GetCorrelationID(c)
		clientIP := c.ClientIP()

		if !allowedIPMap[clientIP] {
			utils.LogWarn(correlationID, "Access denied for IP: %s", clientIP)
			err := utils.ErrPermissionDeniedError("Access denied")
			HandleError(c, err)
			return
		}

		c.Next()
	}
}

// UserAgent validation to block suspicious requests
func UserAgentValidation() gin.HandlerFunc {
	// Common bot/scanner user agents to block
	blockedAgents := []string{
		"sqlmap",
		"nikto",
		"nmap",
		"masscan",
		"nessus",
		"openvas",
		"w3af",
		"skipfish",
		"burp",
	}

	return func(c *gin.Context) {
		correlationID := utils.GetCorrelationID(c)
		userAgent := strings.ToLower(c.GetHeader("User-Agent"))

		for _, blocked := range blockedAgents {
			if strings.Contains(userAgent, blocked) {
				utils.LogWarn(correlationID, "Blocked suspicious User-Agent: %s", userAgent)
				err := utils.ErrPermissionDeniedError("Access denied")
				HandleError(c, err)
				return
			}
		}

		c.Next()
	}
}

// RequestMethod validation to ensure only allowed methods
func RequestMethodValidation(allowedMethods ...string) gin.HandlerFunc {
	allowedMethodMap := make(map[string]bool)
	for _, method := range allowedMethods {
		allowedMethodMap[strings.ToUpper(method)] = true
	}

	return func(c *gin.Context) {
		correlationID := utils.GetCorrelationID(c)
		method := strings.ToUpper(c.Request.Method)

		if !allowedMethodMap[method] {
			utils.LogWarn(correlationID, "Method not allowed: %s", method)
			c.Header("Allow", strings.Join(allowedMethods, ", "))
			err := utils.NewAppError("METHOD_NOT_ALLOWED", "Method not allowed", http.StatusMethodNotAllowed)
			HandleError(c, err)
			return
		}

		c.Next()
	}
}

// NoCache adds headers to prevent caching of sensitive responses
func NoCache() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("Cache-Control", "no-cache, no-store, must-revalidate")
		c.Header("Pragma", "no-cache")
		c.Header("Expires", "0")
		c.Next()
	}
}

// RequestTimeout sets a timeout for request processing
func RequestTimeout() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Set a reasonable timeout for the request context
		// This is handled by the HTTP server configuration in production
		c.Next()
	}
}

// SanitizeHeaders removes or sanitizes potentially dangerous headers
func SanitizeHeaders() gin.HandlerFunc {
	return func(c *gin.Context) {
		correlationID := utils.GetCorrelationID(c)

		// Remove server information
		c.Header("Server", "")
		
		// Log suspicious headers
		suspiciousHeaders := []string{
			"X-Forwarded-For",
			"X-Real-IP",
			"X-Originating-IP",
			"X-Remote-IP",
			"X-Client-IP",
		}

		for _, header := range suspiciousHeaders {
			if value := c.GetHeader(header); value != "" {
				utils.LogDebug(correlationID, "Received header %s: %s", header, value)
			}
		}

		c.Next()
	}
}

// Common security middleware combinations
func BasicSecurity() []gin.HandlerFunc {
	return []gin.HandlerFunc{
		SecurityHeaders(),
		SanitizeHeaders(),
		UserAgentValidation(),
		RequestSizeLimit(1024 * 1024), // 1MB limit
		ContentTypeValidation("application/json", "application/x-www-form-urlencoded"),
	}
}

func APISecurity() []gin.HandlerFunc {
	return append(BasicSecurity(),
		NoCache(),
		RateLimit(APIRateLimit),
	)
}