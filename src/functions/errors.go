package functions

import (
	"reflect"

	"github.com/dusk-inc/dusk-ocean/repos/libs/dusk-core-go/src/models"
	"github.com/dusk-inc/dusk-ocean/repos/libs/dusk-core-go/src/tokens"
)

func IsErrorModel(value any) bool {
	_, isErrorModel := value.(*models.ErrorModel)
	return isErrorModel
}

func MapErrorCodeToHTTPStatus(code string) int {
	switch code {
	case tokens.ErrorCodeInvalidInput:
		return 400
	case tokens.ErrorCodeUnauthorized:
		return 401
	case tokens.ErrorCodeForbidden:
		return 403
	case tokens.ErrorCodeNotFound:
		return 404
	case tokens.ErrorCodeConflict:
		return 409
	case tokens.ErrorCodeRateLimited, tokens.ErrorCodeRecoveryLocked:
		return 429
	case tokens.ErrorCodeNotImplemented:
		return 501
	case tokens.ErrorCodeDatabaseError,
		tokens.ErrorCodeStorageError,
		tokens.ErrorCodeServerError,
		tokens.ErrorCodeInternalError:
		return 500
	case tokens.ErrorCodeNetworkError:
		return 502
	case tokens.ErrorCodeDependencyFailure,
		tokens.ErrorCodeDatabaseUnavailable,
		tokens.ErrorCodeTimeout:
		return 503
	default:
		return 500
	}
}

func ToErrorModel(value any, fallback *models.UnknownErrorInput) *models.ErrorModel {
	if errorModel, isModel := value.(*models.ErrorModel); isModel {
		return errorModel
	}

	fallbackInput := models.UnknownErrorInput{}
	if fallback != nil {
		fallbackInput = *fallback
	}

	message := fallbackInput.Message
	if message == "" {
		if inputError, isError := value.(error); isError && inputError.Error() != "" {
			message = inputError.Error()
		} else {
			message = tokens.ErrorMessageByCode[tokens.ErrorCodeInternalError]
		}
	}

	var details models.ErrorDetails
	if fallbackInput.Details != nil {
		details = fallbackInput.Details
	} else if inputError, isError := value.(error); isError {
		details = models.ErrorDetails{"name": typeName(inputError)}
	}

	return models.NewErrorModel(
		tokens.ErrorCodeInternalError,
		message,
		"",
		nil,
		details,
		nil,
		fallbackInput.CauseCode,
		fallbackInput.CorrelationID,
	)
}

func ToErrorEnvelope(value any, fallback *models.UnknownErrorInput) models.ErrorEnvelope {
	errorModel := ToErrorModel(value, fallback)
	return models.ErrorEnvelope{
		OK: false,
		Error: models.ErrorEnvelopePayload{
			Code:          errorModel.Code,
			Category:      errorModel.Category,
			Message:       errorModel.Message,
			Retryable:     errorModel.Retryable,
			Details:       errorModel.Details,
			CorrelationID: errorModel.CorrelationID,
			CauseCode:     errorModel.CauseCode,
		},
	}
}

func ToHTTPStatus(value any, fallback *models.UnknownErrorInput) int {
	errorModel := ToErrorModel(value, fallback)
	if errorModel.HTTPStatus != nil {
		return *errorModel.HTTPStatus
	}
	return MapErrorCodeToHTTPStatus(errorModel.Code)
}

func typeName(inputError error) string {
	errorType := reflect.TypeOf(inputError)
	if errorType == nil {
		return "Error"
	}
	if errorType.Kind() == reflect.Pointer {
		errorType = errorType.Elem()
	}
	if errorType.Name() == "" {
		return "Error"
	}
	return errorType.Name()
}
