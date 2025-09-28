package middleware

import (
	"fmt"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"hyperlocal-chat-app/utils"
)

// RateLimiter implements token bucket rate limiting
type RateLimiter struct {
	tokens    int
	maxTokens int
	refillRate time.Duration
	lastRefill time.Time
	mutex     sync.Mutex
}

// NewRateLimiter creates a new rate limiter
func NewRateLimiter(maxTokens int, refillRate time.Duration) *RateLimiter {
	return &RateLimiter{
		tokens:     maxTokens,
		maxTokens:  maxTokens,
		refillRate: refillRate,
		lastRefill: time.Now(),
	}
}

// Allow checks if a request is allowed and consumes a token
func (rl *RateLimiter) Allow() bool {
	rl.mutex.Lock()
	defer rl.mutex.Unlock()

	now := time.Now()
	elapsed := now.Sub(rl.lastRefill)

	// Refill tokens based on elapsed time
	if elapsed >= rl.refillRate {
		tokensToAdd := int(elapsed / rl.refillRate)
		rl.tokens = min(rl.maxTokens, rl.tokens+tokensToAdd)
		rl.lastRefill = now
	}

	// Check if we have tokens available
	if rl.tokens > 0 {
		rl.tokens--
		return true
	}

	return false
}

// RateLimitStore manages rate limiters for different keys
type RateLimitStore struct {
	limiters map[string]*RateLimiter
	mutex    sync.RWMutex
	cleanup  time.Duration
}

// NewRateLimitStore creates a new rate limit store
func NewRateLimitStore(cleanupInterval time.Duration) *RateLimitStore {
	store := &RateLimitStore{
		limiters: make(map[string]*RateLimiter),
		cleanup:  cleanupInterval,
	}

	// Start cleanup goroutine
	go store.cleanupRoutine()

	return store
}

// GetLimiter gets or creates a rate limiter for a key
func (rls *RateLimitStore) GetLimiter(key string, maxTokens int, refillRate time.Duration) *RateLimiter {
	rls.mutex.RLock()
	limiter, exists := rls.limiters[key]
	rls.mutex.RUnlock()

	if exists {
		return limiter
	}

	rls.mutex.Lock()
	defer rls.mutex.Unlock()

	// Double-check after acquiring write lock
	if limiter, exists := rls.limiters[key]; exists {
		return limiter
	}

	limiter = NewRateLimiter(maxTokens, refillRate)
	rls.limiters[key] = limiter
	return limiter
}

// cleanupRoutine removes unused rate limiters
func (rls *RateLimitStore) cleanupRoutine() {
	ticker := time.NewTicker(rls.cleanup)
	defer ticker.Stop()

	for range ticker.C {
		rls.mutex.Lock()
		now := time.Now()
		
		for key, limiter := range rls.limiters {
			limiter.mutex.Lock()
			// Remove limiters that haven't been used for a while
			if now.Sub(limiter.lastRefill) > rls.cleanup*2 {
				delete(rls.limiters, key)
			}
			limiter.mutex.Unlock()
		}
		
		rls.mutex.Unlock()
	}
}

// Global rate limit store
var globalRateLimitStore = NewRateLimitStore(5 * time.Minute)

// RateLimitConfig represents rate limiting configuration
type RateLimitConfig struct {
	MaxRequests  int
	WindowSize   time.Duration
	KeyGenerator func(*gin.Context) string
	Message      string
}

// DefaultKeyGenerator generates rate limit key based on IP address
func DefaultKeyGenerator(c *gin.Context) string {
	return c.ClientIP()
}

// SessionKeyGenerator generates rate limit key based on session ID
func SessionKeyGenerator(c *gin.Context) string {
	sessionID := c.GetHeader("X-Session-ID")
	if sessionID == "" {
		return c.ClientIP() // Fallback to IP
	}
	return fmt.Sprintf("session:%s", sessionID)
}

// RoomKeyGenerator generates rate limit key based on room and session
func RoomKeyGenerator(c *gin.Context) string {
	sessionID := c.GetHeader("X-Session-ID")
	roomID := c.Param("id")
	if sessionID == "" {
		sessionID = c.ClientIP()
	}
	return fmt.Sprintf("room:%s:session:%s", roomID, sessionID)
}

// RateLimit creates a rate limiting middleware
func RateLimit(config RateLimitConfig) gin.HandlerFunc {
	if config.KeyGenerator == nil {
		config.KeyGenerator = DefaultKeyGenerator
	}
	
	if config.Message == "" {
		config.Message = "Rate limit exceeded"
	}

	return func(c *gin.Context) {
		correlationID := utils.GetCorrelationID(c)
		key := config.KeyGenerator(c)
		
		limiter := globalRateLimitStore.GetLimiter(key, config.MaxRequests, config.WindowSize)
		
		if !limiter.Allow() {
			utils.LogWarn(correlationID, "Rate limit exceeded for key: %s", key)
			err := utils.ErrRateLimitExceededError(config.Message).WithCorrelationID(correlationID)
			HandleError(c, err)
			return
		}

		utils.LogDebug(correlationID, "Rate limit check passed for key: %s", key)
		c.Next()
	}
}

// Common rate limit configurations
var (
	// General API rate limit: 100 requests per minute
	APIRateLimit = RateLimitConfig{
		MaxRequests: 100,
		WindowSize:  time.Minute,
		Message:     "API rate limit exceeded (100 requests per minute)",
	}

	// Room creation rate limit: 5 rooms per hour per session
	RoomCreationRateLimit = RateLimitConfig{
		MaxRequests:  5,
		WindowSize:   time.Hour,
		KeyGenerator: SessionKeyGenerator,
		Message:      "Room creation rate limit exceeded (5 rooms per hour)",
	}

	// Message sending rate limit: 60 messages per minute per session per room
	MessageRateLimit = RateLimitConfig{
		MaxRequests:  60,
		WindowSize:   time.Minute,
		KeyGenerator: RoomKeyGenerator,
		Message:      "Message rate limit exceeded (60 messages per minute per room)",
	}

	// User location update rate limit: 30 updates per minute per session
	LocationUpdateRateLimit = RateLimitConfig{
		MaxRequests:  30,
		WindowSize:   time.Minute,
		KeyGenerator: SessionKeyGenerator,
		Message:      "Location update rate limit exceeded (30 updates per minute)",
	}

	// Room joining rate limit: 20 joins per hour per session
	RoomJoinRateLimit = RateLimitConfig{
		MaxRequests:  20,
		WindowSize:   time.Hour,
		KeyGenerator: SessionKeyGenerator,
		Message:      "Room join rate limit exceeded (20 joins per hour)",
	}
)

// WebSocket rate limiting for message sending
type WebSocketRateLimiter struct {
	store *RateLimitStore
}

// NewWebSocketRateLimiter creates a WebSocket rate limiter
func NewWebSocketRateLimiter() *WebSocketRateLimiter {
	return &WebSocketRateLimiter{
		store: NewRateLimitStore(5 * time.Minute),
	}
}

// CheckMessageRate checks if a WebSocket message is within rate limits
func (wrl *WebSocketRateLimiter) CheckMessageRate(sessionID, roomID string) bool {
	key := fmt.Sprintf("ws:room:%s:session:%s", roomID, sessionID)
	limiter := wrl.store.GetLimiter(key, 60, time.Minute) // 60 messages per minute
	return limiter.Allow()
}

// Global WebSocket rate limiter
var GlobalWebSocketRateLimiter = NewWebSocketRateLimiter()

// Helper function for min
func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}