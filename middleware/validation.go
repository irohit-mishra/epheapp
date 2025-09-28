package middleware

import (
	"encoding/json"
	"fmt"
	"io"
	"regexp"
	"strconv"

	"github.com/gin-gonic/gin"
	"hyperlocal-chat-app/utils"
)

// ValidationRule represents a validation rule for a field
type ValidationRule struct {
	Field     string
	Required  bool
	MinLength int
	MaxLength int
	Pattern   *regexp.Regexp
	Min       *float64
	Max       *float64
	Custom    func(interface{}) error
}

// Validator provides input validation functionality
type Validator struct {
	rules map[string][]ValidationRule
}

// NewValidator creates a new validator instance
func NewValidator() *Validator {
	return &Validator{
		rules: make(map[string][]ValidationRule),
	}
}

// AddRule adds a validation rule for a specific endpoint
func (v *Validator) AddRule(endpoint string, rule ValidationRule) {
	v.rules[endpoint] = append(v.rules[endpoint], rule)
}

// ValidateJSON validates JSON request body against defined rules
func (v *Validator) ValidateJSON(endpoint string) gin.HandlerFunc {
	return func(c *gin.Context) {
		correlationID := utils.GetCorrelationID(c)
		
		// Read request body
		body, err := io.ReadAll(c.Request.Body)
		if err != nil {
			utils.LogError(correlationID, "Failed to read request body: %v", err)
			HandleError(c, utils.ErrBadRequestError("Failed to read request body"))
			return
		}

		// Parse JSON
		var data map[string]interface{}
		if len(body) > 0 {
			if err := json.Unmarshal(body, &data); err != nil {
				utils.LogError(correlationID, "Invalid JSON in request body: %v", err)
				HandleError(c, utils.ErrBadRequestError("Invalid JSON format"))
				return
			}
		} else {
			data = make(map[string]interface{})
		}

		// Validate against rules
		if rules, exists := v.rules[endpoint]; exists {
			for _, rule := range rules {
				if err := v.validateField(data, rule); err != nil {
					utils.LogError(correlationID, "Validation failed for field %s: %v", rule.Field, err)
					HandleError(c, err)
					return
				}
			}
		}

		// Store validated data in context
		c.Set("validated_data", data)
		c.Next()
	}
}

// validateField validates a single field against a rule
func (v *Validator) validateField(data map[string]interface{}, rule ValidationRule) error {
	value, exists := data[rule.Field]

	// Check required fields
	if rule.Required && (!exists || value == nil || value == "") {
		return utils.NewValidationError(rule.Field, "field is required")
	}

	// Skip validation if field is not present and not required
	if !exists || value == nil {
		return nil
	}

	// Convert value to string for string validations
	strValue := fmt.Sprintf("%v", value)

	// Length validations
	if rule.MinLength > 0 && len(strValue) < rule.MinLength {
		return utils.NewValidationError(rule.Field, 
			fmt.Sprintf("minimum length is %d characters", rule.MinLength))
	}

	if rule.MaxLength > 0 && len(strValue) > rule.MaxLength {
		return utils.NewValidationError(rule.Field, 
			fmt.Sprintf("maximum length is %d characters", rule.MaxLength))
	}

	// Pattern validation
	if rule.Pattern != nil && !rule.Pattern.MatchString(strValue) {
		return utils.NewValidationError(rule.Field, "invalid format")
	}

	// Numeric validations
	if rule.Min != nil || rule.Max != nil {
		numValue, err := v.convertToFloat(value)
		if err != nil {
			return utils.NewValidationError(rule.Field, "must be a valid number")
		}

		if rule.Min != nil && numValue < *rule.Min {
			return utils.NewValidationError(rule.Field, 
				fmt.Sprintf("minimum value is %v", *rule.Min))
		}

		if rule.Max != nil && numValue > *rule.Max {
			return utils.NewValidationError(rule.Field, 
				fmt.Sprintf("maximum value is %v", *rule.Max))
		}
	}

	// Custom validation
	if rule.Custom != nil {
		if err := rule.Custom(value); err != nil {
			return utils.NewValidationError(rule.Field, err.Error())
		}
	}

	return nil
}

// convertToFloat converts various numeric types to float64
func (v *Validator) convertToFloat(value interface{}) (float64, error) {
	switch v := value.(type) {
	case float64:
		return v, nil
	case float32:
		return float64(v), nil
	case int:
		return float64(v), nil
	case int32:
		return float64(v), nil
	case int64:
		return float64(v), nil
	case string:
		return strconv.ParseFloat(v, 64)
	default:
		return 0, fmt.Errorf("cannot convert %T to float64", value)
	}
}

// Common validation patterns
var (
	RoomIDPattern    = regexp.MustCompile(`^\d{6}$`)
	UsernamePattern  = regexp.MustCompile(`^[a-zA-Z0-9_-]{3,20}$`)
	SessionIDPattern = regexp.MustCompile(`^[a-fA-F0-9-]{36}$`)
)

// Common validation functions
func ValidateCoordinates(value interface{}) error {
	coords, ok := value.([]interface{})
	if !ok || len(coords) != 2 {
		return fmt.Errorf("coordinates must be an array of 2 numbers")
	}

	for i, coord := range coords {
		if _, ok := coord.(float64); !ok {
			return fmt.Errorf("coordinate %d must be a number", i)
		}
	}

	longitude := coords[0].(float64)
	latitude := coords[1].(float64)

	if longitude < -180 || longitude > 180 {
		return fmt.Errorf("longitude must be between -180 and 180")
	}

	if latitude < -90 || latitude > 90 {
		return fmt.Errorf("latitude must be between -90 and 90")
	}

	return nil
}

func ValidateRoomMode(value interface{}) error {
	mode, ok := value.(string)
	if !ok {
		return fmt.Errorf("room mode must be a string")
	}

	if mode != "interactive" && mode != "read_only" {
		return fmt.Errorf("room mode must be 'interactive' or 'read_only'")
	}

	return nil
}

// Predefined validators for common endpoints
func SetupCommonValidators(validator *Validator) {
	// User creation validation
	validator.AddRule("POST /api/users", ValidationRule{
		Field:    "location",
		Required: true,
		Custom:   ValidateCoordinates,
	})

	// Room creation validation
	validator.AddRule("POST /api/rooms", ValidationRule{
		Field:     "name",
		Required:  true,
		MinLength: 1,
		MaxLength: 100,
	})

	validator.AddRule("POST /api/rooms", ValidationRule{
		Field:     "description",
		Required:  false,
		MaxLength: 500,
	})

	validator.AddRule("POST /api/rooms", ValidationRule{
		Field:    "location",
		Required: true,
		Custom:   ValidateCoordinates,
	})

	minRadius := 10.0
	maxRadius := 1000.0
	validator.AddRule("POST /api/rooms", ValidationRule{
		Field:    "radius",
		Required: true,
		Min:      &minRadius,
		Max:      &maxRadius,
	})

	minDuration := 1.0
	maxDuration := 24.0
	validator.AddRule("POST /api/rooms", ValidationRule{
		Field:    "duration",
		Required: true,
		Min:      &minDuration,
		Max:      &maxDuration,
	})

	validator.AddRule("POST /api/rooms", ValidationRule{
		Field:    "mode",
		Required: true,
		Custom:   ValidateRoomMode,
	})

	// Room joining validation
	validator.AddRule("POST /api/rooms/join", ValidationRule{
		Field:    "room_id",
		Required: true,
		Pattern:  RoomIDPattern,
	})

	validator.AddRule("POST /api/rooms/join", ValidationRule{
		Field:    "location",
		Required: true,
		Custom:   ValidateCoordinates,
	})

	// Location update validation
	validator.AddRule("PUT /api/users/location", ValidationRule{
		Field:    "location",
		Required: true,
		Custom:   ValidateCoordinates,
	})
}

// ValidateQueryParams validates query parameters
func ValidateQueryParams(rules map[string]ValidationRule) gin.HandlerFunc {
	return func(c *gin.Context) {
		correlationID := utils.GetCorrelationID(c)

		for param, rule := range rules {
			value := c.Query(param)
			
			// Create a map to use existing validation logic
			data := map[string]interface{}{param: value}
			
			validator := NewValidator()
			if err := validator.validateField(data, rule); err != nil {
				utils.LogError(correlationID, "Query parameter validation failed for %s: %v", param, err)
				HandleError(c, err)
				return
			}
		}

		c.Next()
	}
}