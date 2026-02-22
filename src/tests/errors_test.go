package tests

import (
	"errors"
	"reflect"
	"testing"

	"github.com/dusk-inc/dusk-ocean/repos/libs/dusk-core-go/src/functions"
	"github.com/dusk-inc/dusk-ocean/repos/libs/dusk-core-go/src/models"
	"github.com/dusk-inc/dusk-ocean/repos/libs/dusk-core-go/src/tokens"
)

func boolPointer(input bool) *bool {
	return &input
}

func intPointer(input int) *int {
	return &input
}

func TestDomain__ErrorModelDefaults__AppliesCodeBasedDefaults(t *testing.T) {
	errorModel := models.NewErrorModel(tokens.ErrorCodeRateLimited, "", "", nil, nil, nil, "", "")

	if errorModel.Name != "ErrorModel" {
		t.Fatalf("expected ErrorModel name, got %s", errorModel.Name)
	}
	if errorModel.Code != tokens.ErrorCodeRateLimited {
		t.Fatalf("expected %s, got %s", tokens.ErrorCodeRateLimited, errorModel.Code)
	}
	if errorModel.Category != tokens.ErrorCategoryRateLimit {
		t.Fatalf("expected %s, got %s", tokens.ErrorCategoryRateLimit, errorModel.Category)
	}
	if !errorModel.Retryable {
		t.Fatal("expected retryable true")
	}
	if errorModel.Message != "Too many requests were received." {
		t.Fatalf("unexpected message: %s", errorModel.Message)
	}
}

func TestDomain__ErrorModelCustomFields__PreservesOverrides(t *testing.T) {
	errorModel := models.NewErrorModel(
		tokens.ErrorCodeDependencyFailure,
		"Cache unavailable.",
		tokens.ErrorCategoryDependency,
		boolPointer(false),
		models.ErrorDetails{"dependency": "redis"},
		intPointer(502),
		"REDIS_DOWN",
		"req-1",
	)

	if errorModel.Message != "Cache unavailable." {
		t.Fatalf("unexpected message: %s", errorModel.Message)
	}
	if errorModel.Retryable {
		t.Fatal("expected retryable false")
	}
	if errorModel.HTTPStatus == nil || *errorModel.HTTPStatus != 502 {
		t.Fatalf("expected status 502, got %v", errorModel.HTTPStatus)
	}
	if !reflect.DeepEqual(errorModel.Details, models.ErrorDetails{"dependency": "redis"}) {
		t.Fatalf("unexpected details: %v", errorModel.Details)
	}
	if errorModel.CorrelationID != "req-1" {
		t.Fatalf("expected req-1, got %s", errorModel.CorrelationID)
	}
	if errorModel.CauseCode != "REDIS_DOWN" {
		t.Fatalf("expected REDIS_DOWN, got %s", errorModel.CauseCode)
	}
}

func TestDomain__IsErrorModel__ReturnsTrueForModel(t *testing.T) {
	if !functions.IsErrorModel(models.NewErrorModel(tokens.ErrorCodeInternalError, "", "", nil, nil, nil, "", "")) {
		t.Fatal("expected true")
	}
}

func TestComplement__IsErrorModel__ReturnsFalseForGenericError(t *testing.T) {
	if functions.IsErrorModel(errors.New("boom")) {
		t.Fatal("expected false")
	}
}

func TestDomain__MapErrorCodeToHTTPStatus__MapsKnownCodes(t *testing.T) {
	if functions.MapErrorCodeToHTTPStatus(tokens.ErrorCodeInvalidInput) != 400 {
		t.Fatal("expected 400")
	}
	if functions.MapErrorCodeToHTTPStatus(tokens.ErrorCodeUnauthorized) != 401 {
		t.Fatal("expected 401")
	}
	if functions.MapErrorCodeToHTTPStatus(tokens.ErrorCodeForbidden) != 403 {
		t.Fatal("expected 403")
	}
	if functions.MapErrorCodeToHTTPStatus(tokens.ErrorCodeNotFound) != 404 {
		t.Fatal("expected 404")
	}
	if functions.MapErrorCodeToHTTPStatus(tokens.ErrorCodeConflict) != 409 {
		t.Fatal("expected 409")
	}
	if functions.MapErrorCodeToHTTPStatus(tokens.ErrorCodeRateLimited) != 429 {
		t.Fatal("expected 429")
	}
	if functions.MapErrorCodeToHTTPStatus(tokens.ErrorCodeNotImplemented) != 501 {
		t.Fatal("expected 501")
	}
	if functions.MapErrorCodeToHTTPStatus(tokens.ErrorCodeDependencyFailure) != 503 {
		t.Fatal("expected 503")
	}
}

func TestDomain__ToHTTPStatus__OverrideStatusWins(t *testing.T) {
	errorModel := models.NewErrorModel(tokens.ErrorCodeDependencyFailure, "", "", nil, nil, intPointer(502), "", "")
	if functions.ToHTTPStatus(errorModel, nil) != 502 {
		t.Fatal("expected 502")
	}
}

func TestDomain__ToErrorModel__PassesThrough(t *testing.T) {
	input := models.NewErrorModel(tokens.ErrorCodeNotFound, "Certificate not found.", "", nil, nil, nil, "", "")
	result := functions.ToErrorModel(input, nil)
	if result != input {
		t.Fatal("expected same instance")
	}
}

func TestComplement__ToErrorModel__CreatesInternalError(t *testing.T) {
	result := functions.ToErrorModel(errors.New("boom"), nil)
	if result.Code != tokens.ErrorCodeInternalError {
		t.Fatalf("expected %s, got %s", tokens.ErrorCodeInternalError, result.Code)
	}
	if result.Message != "boom" {
		t.Fatalf("expected boom, got %s", result.Message)
	}
	if result.Details == nil {
		t.Fatal("expected details")
	}
}

func TestDomain__ToErrorEnvelope__SerializesFields(t *testing.T) {
	input := models.NewErrorModel(
		tokens.ErrorCodeForbidden,
		"Forbidden route.",
		"",
		nil,
		models.ErrorDetails{"scope": "pay:recovery"},
		nil,
		"MISSING_SCOPE",
		"req-2",
	)

	envelope := functions.ToErrorEnvelope(input, nil)
	if envelope.OK {
		t.Fatal("expected ok=false")
	}
	if envelope.Error.Code != tokens.ErrorCodeForbidden {
		t.Fatalf("expected %s, got %s", tokens.ErrorCodeForbidden, envelope.Error.Code)
	}
	if envelope.Error.Category != tokens.ErrorCategoryAccess {
		t.Fatalf("expected %s, got %s", tokens.ErrorCategoryAccess, envelope.Error.Category)
	}
	if envelope.Error.Message != "Forbidden route." {
		t.Fatalf("unexpected message: %s", envelope.Error.Message)
	}
	if envelope.Error.Retryable {
		t.Fatal("expected retryable false")
	}
	if envelope.Error.CorrelationID != "req-2" {
		t.Fatalf("expected req-2, got %s", envelope.Error.CorrelationID)
	}
	if envelope.Error.CauseCode != "MISSING_SCOPE" {
		t.Fatalf("expected MISSING_SCOPE, got %s", envelope.Error.CauseCode)
	}
}
