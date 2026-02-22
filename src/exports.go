package src

import (
	"io"
	"net/http"

	"github.com/dusk-inc/dusk-ocean/repos/libs/dusk-core-go/src/functions"
	"github.com/dusk-inc/dusk-ocean/repos/libs/dusk-core-go/src/models"
	"github.com/dusk-inc/dusk-ocean/repos/libs/dusk-core-go/src/tokens"
)

type (
	ErrorModel        = models.ErrorModel
	UnknownErrorInput = models.UnknownErrorInput
	ErrorEnvelope     = models.ErrorEnvelope
	ErrorDetails      = models.ErrorDetails
)

const (
	ErrorCodeInvalidInput        = tokens.ErrorCodeInvalidInput
	ErrorCodeUnauthorized        = tokens.ErrorCodeUnauthorized
	ErrorCodeForbidden           = tokens.ErrorCodeForbidden
	ErrorCodeNotFound            = tokens.ErrorCodeNotFound
	ErrorCodeConflict            = tokens.ErrorCodeConflict
	ErrorCodeRateLimited         = tokens.ErrorCodeRateLimited
	ErrorCodeRecoveryLocked      = tokens.ErrorCodeRecoveryLocked
	ErrorCodeDatabaseError       = tokens.ErrorCodeDatabaseError
	ErrorCodeStorageError        = tokens.ErrorCodeStorageError
	ErrorCodeServerError         = tokens.ErrorCodeServerError
	ErrorCodeNetworkError        = tokens.ErrorCodeNetworkError
	ErrorCodeDependencyFailure   = tokens.ErrorCodeDependencyFailure
	ErrorCodeDatabaseUnavailable = tokens.ErrorCodeDatabaseUnavailable
	ErrorCodeTimeout             = tokens.ErrorCodeTimeout
	ErrorCodeInternalError       = tokens.ErrorCodeInternalError
	ErrorCodeNotImplemented      = tokens.ErrorCodeNotImplemented
)

func ReadStreamToBuffer(stream io.Reader) ([]byte, error) {
	return functions.ReadStreamToBuffer(stream)
}

func ToErrorModel(value any, fallback *models.UnknownErrorInput) *models.ErrorModel {
	return functions.ToErrorModel(value, fallback)
}

func ToErrorEnvelope(value any, fallback *models.UnknownErrorInput) models.ErrorEnvelope {
	return functions.ToErrorEnvelope(value, fallback)
}

func ToHTTPStatus(value any, fallback *models.UnknownErrorInput) int {
	return functions.ToHTTPStatus(value, fallback)
}

func ParseAPIErrorBody(response *http.Response) models.APIErrorPayload {
	return functions.ParseAPIErrorBody(response)
}
