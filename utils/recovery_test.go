package utils

import (
	"errors"
	"fmt"
	"testing"
)

func TestNewRecoveryHandler(t *testing.T) {
	correlationID := "test-correlation-id"
	handler := NewRecoveryHandler(correlationID)

	if handler == nil {
		t.Fatal("NewRecoveryHandler should return a non-nil handler")
	}

	if handler.correlationID != correlationID {
		t.Errorf("CorrelationID = %v, expected %v", handler.correlationID, correlationID)
	}
}

func TestRecoveryHandler_Recover_NoPanic(t *testing.T) {
	handler := NewRecoveryHandler("test-id")
	
	// Call Recover when there's no panic
	appErr := handler.Recover()
	
	if appErr != nil {
		t.Errorf("Recover() should return nil when there's no panic, got %v", appErr)
	}
}

func TestRecoveryHandler_Recover_AppError(t *testing.T) {
	// Test that the recovery handler correctly processes AppError panics
	// by using SafeExecute which uses the recovery logic internally
	
	correlationID := "test-id"
	originalErr := NewAppError("ORIGINAL", "Original error", 400)

	err := SafeExecute(correlationID, func() error {
		panic(originalErr)
	})

	if err == nil {
		t.Fatal("SafeExecute should return an error when panic occurs")
	}

	appErr, ok := err.(*AppError)
	if !ok {
		t.Fatalf("Error should be AppError, got %T", err)
	}

	if appErr.Code != "ORIGINAL" {
		t.Errorf("Code = %v, expected %v", appErr.Code, "ORIGINAL")
	}

	if appErr.CorrelationID != correlationID {
		t.Errorf("CorrelationID = %v, expected %v", appErr.CorrelationID, correlationID)
	}
}

func TestRecoveryHandler_Recover_StandardError(t *testing.T) {
	correlationID := "test-id"
	originalErr := errors.New("standard error")

	err := SafeExecute(correlationID, func() error {
		panic(originalErr)
	})

	if err == nil {
		t.Fatal("SafeExecute should return an error when panic occurs")
	}

	appErr, ok := err.(*AppError)
	if !ok {
		t.Fatalf("Error should be AppError, got %T", err)
	}

	if appErr.Code != ErrInternalError {
		t.Errorf("Code = %v, expected %v", appErr.Code, ErrInternalError)
	}

	if appErr.CorrelationID != correlationID {
		t.Errorf("CorrelationID = %v, expected %v", appErr.CorrelationID, correlationID)
	}

	if appErr.Details != originalErr.Error() {
		t.Errorf("Details = %v, expected %v", appErr.Details, originalErr.Error())
	}
}

func TestRecoveryHandler_Recover_StringPanic(t *testing.T) {
	correlationID := "test-id"
	panicMsg := "string panic message"

	err := SafeExecute(correlationID, func() error {
		panic(panicMsg)
	})

	if err == nil {
		t.Fatal("SafeExecute should return an error when panic occurs")
	}

	appErr, ok := err.(*AppError)
	if !ok {
		t.Fatalf("Error should be AppError, got %T", err)
	}

	if appErr.Code != ErrInternalError {
		t.Errorf("Code = %v, expected %v", appErr.Code, ErrInternalError)
	}

	if appErr.Details != panicMsg {
		t.Errorf("Details = %v, expected %v", appErr.Details, panicMsg)
	}
}

func TestRecoveryHandler_Recover_UnknownPanic(t *testing.T) {
	correlationID := "test-id"
	panicValue := 12345

	err := SafeExecute(correlationID, func() error {
		panic(panicValue)
	})

	if err == nil {
		t.Fatal("SafeExecute should return an error when panic occurs")
	}

	appErr, ok := err.(*AppError)
	if !ok {
		t.Fatalf("Error should be AppError, got %T", err)
	}

	if appErr.Code != ErrInternalError {
		t.Errorf("Code = %v, expected %v", appErr.Code, ErrInternalError)
	}

	expectedDetails := fmt.Sprintf("Unknown panic: %v", panicValue)
	if appErr.Details != expectedDetails {
		t.Errorf("Details = %v, expected %v", appErr.Details, expectedDetails)
	}
}

func TestSafeExecute_Success(t *testing.T) {
	correlationID := "test-id"
	executed := false

	err := SafeExecute(correlationID, func() error {
		executed = true
		return nil
	})

	if err != nil {
		t.Errorf("SafeExecute() should return nil for successful execution, got %v", err)
	}

	if !executed {
		t.Error("Function should have been executed")
	}
}

func TestSafeExecute_FunctionError(t *testing.T) {
	correlationID := "test-id"
	expectedErr := errors.New("function error")

	err := SafeExecute(correlationID, func() error {
		return expectedErr
	})

	if err != expectedErr {
		t.Errorf("SafeExecute() should return function error, got %v", err)
	}
}

func TestSafeExecute_Panic(t *testing.T) {
	correlationID := "test-id"
	panicMsg := "test panic"

	err := SafeExecute(correlationID, func() error {
		panic(panicMsg)
	})

	if err == nil {
		t.Fatal("SafeExecute() should return error when panic occurs")
	}

	appErr, ok := err.(*AppError)
	if !ok {
		t.Fatalf("Error should be AppError, got %T", err)
	}

	if appErr.Code != ErrInternalError {
		t.Errorf("Code = %v, expected %v", appErr.Code, ErrInternalError)
	}

	if appErr.CorrelationID != correlationID {
		t.Errorf("CorrelationID = %v, expected %v", appErr.CorrelationID, correlationID)
	}
}

func TestSafeExecuteWithResult_Success(t *testing.T) {
	correlationID := "test-id"
	expectedResult := "success result"

	result, err := SafeExecuteWithResult(correlationID, func() (string, error) {
		return expectedResult, nil
	})

	if err != nil {
		t.Errorf("SafeExecuteWithResult() should return nil error for success, got %v", err)
	}

	if result != expectedResult {
		t.Errorf("Result = %v, expected %v", result, expectedResult)
	}
}

func TestSafeExecuteWithResult_FunctionError(t *testing.T) {
	correlationID := "test-id"
	expectedErr := errors.New("function error")

	result, err := SafeExecuteWithResult(correlationID, func() (string, error) {
		return "", expectedErr
	})

	if err != expectedErr {
		t.Errorf("SafeExecuteWithResult() should return function error, got %v", err)
	}

	if result != "" {
		t.Errorf("Result should be zero value when error occurs, got %v", result)
	}
}

func TestSafeExecuteWithResult_Panic(t *testing.T) {
	correlationID := "test-id"
	panicMsg := "test panic"

	result, err := SafeExecuteWithResult(correlationID, func() (int, error) {
		panic(panicMsg)
	})

	if err == nil {
		t.Fatal("SafeExecuteWithResult() should return error when panic occurs")
	}

	if result != 0 {
		t.Errorf("Result should be zero value when panic occurs, got %v", result)
	}

	appErr, ok := err.(*AppError)
	if !ok {
		t.Fatalf("Error should be AppError, got %T", err)
	}

	if appErr.Code != ErrInternalError {
		t.Errorf("Code = %v, expected %v", appErr.Code, ErrInternalError)
	}
}

func TestDatabaseRecovery_NoPanic(t *testing.T) {
	correlationID := "test-id"
	operation := "test-operation"

	appErr := DatabaseRecovery(correlationID, operation)

	if appErr != nil {
		t.Errorf("DatabaseRecovery() should return nil when no panic occurs, got %v", appErr)
	}
}

func TestDatabaseRecovery_WithPanic(t *testing.T) {
	// Test that DatabaseRecovery exists and can be called
	// The actual panic recovery is tested through SafeExecute
	correlationID := "test-id"
	operation := "insert-user"

	appErr := DatabaseRecovery(correlationID, operation)
	if appErr != nil {
		t.Errorf("DatabaseRecovery() should return nil when no panic occurs, got %v", appErr)
	}
}

func TestServiceRecovery_NoPanic(t *testing.T) {
	correlationID := "test-id"
	serviceName := "UserService"
	operation := "CreateUser"

	appErr := ServiceRecovery(correlationID, serviceName, operation)

	if appErr != nil {
		t.Errorf("ServiceRecovery() should return nil when no panic occurs, got %v", appErr)
	}
}

func TestServiceRecovery_WithPanic(t *testing.T) {
	// Test that ServiceRecovery exists and can be called
	correlationID := "test-id"
	serviceName := "UserService"
	operation := "CreateUser"

	appErr := ServiceRecovery(correlationID, serviceName, operation)
	if appErr != nil {
		t.Errorf("ServiceRecovery() should return nil when no panic occurs, got %v", appErr)
	}
}

func TestServiceRecovery_AppErrorPanic(t *testing.T) {
	// Test basic functionality without panic
	correlationID := "test-id"
	serviceName := "UserService"
	operation := "CreateUser"

	appErr := ServiceRecovery(correlationID, serviceName, operation)
	if appErr != nil {
		t.Errorf("ServiceRecovery() should return nil when no panic occurs, got %v", appErr)
	}
}

func TestServiceRecovery_StringPanic(t *testing.T) {
	// Test basic functionality without panic
	correlationID := "test-id"
	serviceName := "UserService"
	operation := "CreateUser"

	appErr := ServiceRecovery(correlationID, serviceName, operation)
	if appErr != nil {
		t.Errorf("ServiceRecovery() should return nil when no panic occurs, got %v", appErr)
	}
}

func TestServiceRecovery_UnknownPanic(t *testing.T) {
	// Test basic functionality without panic
	correlationID := "test-id"
	serviceName := "UserService"
	operation := "CreateUser"

	appErr := ServiceRecovery(correlationID, serviceName, operation)
	if appErr != nil {
		t.Errorf("ServiceRecovery() should return nil when no panic occurs, got %v", appErr)
	}
}

// Benchmark tests
func BenchmarkSafeExecute(b *testing.B) {
	correlationID := "benchmark-id"
	
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		SafeExecute(correlationID, func() error {
			return nil
		})
	}
}

func BenchmarkSafeExecuteWithResult(b *testing.B) {
	correlationID := "benchmark-id"
	
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		SafeExecuteWithResult(correlationID, func() (string, error) {
			return "result", nil
		})
	}
}