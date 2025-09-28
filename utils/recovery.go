package utils

import (
	"fmt"
	"runtime/debug"
)

// RecoveryHandler handles panics in service and repository layers
type RecoveryHandler struct {
	correlationID string
}

// NewRecoveryHandler creates a new recovery handler
func NewRecoveryHandler(correlationID string) *RecoveryHandler {
	return &RecoveryHandler{
		correlationID: correlationID,
	}
}

// Recover handles panic recovery and returns an appropriate error
func (rh *RecoveryHandler) Recover() *AppError {
	if recovered := recover(); recovered != nil {
		// Log the panic with stack trace
		LogError(rh.correlationID, "Panic recovered: %v\nStack trace:\n%s", 
			recovered, string(debug.Stack()))

		switch err := recovered.(type) {
		case *AppError:
			return err.WithCorrelationID(rh.correlationID)
		case error:
			return NewInternalError(err.Error()).WithCorrelationID(rh.correlationID)
		case string:
			return NewInternalError(err).WithCorrelationID(rh.correlationID)
		default:
			return NewInternalError(fmt.Sprintf("Unknown panic: %v", recovered)).
				WithCorrelationID(rh.correlationID)
		}
	}
	return nil
}

// SafeExecute executes a function with panic recovery
func SafeExecute(correlationID string, fn func() error) (err error) {
	defer func() {
		if recovered := recover(); recovered != nil {
			LogError(correlationID, "Panic in SafeExecute: %v\nStack trace:\n%s", 
				recovered, string(debug.Stack()))

			switch e := recovered.(type) {
			case *AppError:
				err = e.WithCorrelationID(correlationID)
			case error:
				err = NewInternalError(e.Error()).WithCorrelationID(correlationID)
			case string:
				err = NewInternalError(e).WithCorrelationID(correlationID)
			default:
				err = NewInternalError(fmt.Sprintf("Unknown panic: %v", recovered)).
					WithCorrelationID(correlationID)
			}
		}
	}()

	return fn()
}

// SafeExecuteWithResult executes a function with panic recovery and returns result
func SafeExecuteWithResult[T any](correlationID string, fn func() (T, error)) (result T, err error) {
	defer func() {
		if recovered := recover(); recovered != nil {
			LogError(correlationID, "Panic in SafeExecuteWithResult: %v\nStack trace:\n%s", 
				recovered, string(debug.Stack()))

			var zero T
			result = zero

			switch e := recovered.(type) {
			case *AppError:
				err = e.WithCorrelationID(correlationID)
			case error:
				err = NewInternalError(e.Error()).WithCorrelationID(correlationID)
			case string:
				err = NewInternalError(e).WithCorrelationID(correlationID)
			default:
				err = NewInternalError(fmt.Sprintf("Unknown panic: %v", recovered)).
					WithCorrelationID(correlationID)
			}
		}
	}()

	return fn()
}

// DatabaseRecovery handles database operation panics
func DatabaseRecovery(correlationID, operation string) *AppError {
	if recovered := recover(); recovered != nil {
		LogError(correlationID, "Database panic in operation '%s': %v\nStack trace:\n%s", 
			operation, recovered, string(debug.Stack()))

		switch err := recovered.(type) {
		case *AppError:
			return err.WithCorrelationID(correlationID)
		case error:
			return NewDatabaseError(operation, err).WithCorrelationID(correlationID)
		case string:
			return NewDatabaseError(operation, fmt.Errorf("%s", err)).WithCorrelationID(correlationID)
		default:
			return NewDatabaseError(operation, fmt.Errorf("unknown panic: %v", recovered)).
				WithCorrelationID(correlationID)
		}
	}
	return nil
}

// ServiceRecovery handles service layer panics
func ServiceRecovery(correlationID, serviceName, operation string) *AppError {
	if recovered := recover(); recovered != nil {
		LogError(correlationID, "Service panic in %s.%s: %v\nStack trace:\n%s", 
			serviceName, operation, recovered, string(debug.Stack()))

		switch err := recovered.(type) {
		case *AppError:
			return err.WithCorrelationID(correlationID)
		case error:
			return NewInternalError(fmt.Sprintf("%s.%s failed: %v", serviceName, operation, err)).
				WithCorrelationID(correlationID)
		case string:
			return NewInternalError(fmt.Sprintf("%s.%s failed: %s", serviceName, operation, err)).
				WithCorrelationID(correlationID)
		default:
			return NewInternalError(fmt.Sprintf("%s.%s failed: unknown panic %v", serviceName, operation, recovered)).
				WithCorrelationID(correlationID)
		}
	}
	return nil
}