package models

import "github.com/dusk-inc/dusk-ocean/repos/libs/dusk-core-go/src/tokens"

type ErrorDetails map[string]any

type ErrorModel struct {
	Name          string
	Code          string
	Category      string
	Retryable     bool
	Message       string
	Details       ErrorDetails
	HTTPStatus    *int
	CauseCode     string
	CorrelationID string
}

func NewErrorModel(
	code string,
	message string,
	category string,
	retryable *bool,
	details ErrorDetails,
	httpStatus *int,
	causeCode string,
	correlationID string,
) *ErrorModel {
	resolvedMessage := message
	if resolvedMessage == "" {
		if fallback, ok := tokens.ErrorMessageByCode[code]; ok {
			resolvedMessage = fallback
		} else {
			resolvedMessage = "An error occurred."
		}
	}

	resolvedCategory := category
	if resolvedCategory == "" {
		if fallback, ok := tokens.ErrorCategoryByCode[code]; ok {
			resolvedCategory = fallback
		} else {
			resolvedCategory = tokens.ErrorCategoryInternal
		}
	}

	resolvedRetryable := false
	if retryable != nil {
		resolvedRetryable = *retryable
	} else if fallback, ok := tokens.ErrorRetryableByCode[code]; ok {
		resolvedRetryable = fallback
	}

	return &ErrorModel{
		Name:          "ErrorModel",
		Code:          code,
		Category:      resolvedCategory,
		Retryable:     resolvedRetryable,
		Message:       resolvedMessage,
		Details:       details,
		HTTPStatus:    httpStatus,
		CauseCode:     causeCode,
		CorrelationID: correlationID,
	}
}

func (errorModel *ErrorModel) Error() string {
	return errorModel.Message
}

type ErrorEnvelopePayload struct {
	Code          string       `json:"code"`
	Category      string       `json:"category"`
	Message       string       `json:"message"`
	Retryable     bool         `json:"retryable"`
	Details       ErrorDetails `json:"details,omitempty"`
	CorrelationID string       `json:"correlationId,omitempty"`
	CauseCode     string       `json:"causeCode,omitempty"`
}

type ErrorEnvelope struct {
	OK    bool                 `json:"ok"`
	Error ErrorEnvelopePayload `json:"error"`
}

type UnknownErrorInput struct {
	Message       string
	Details       ErrorDetails
	CorrelationID string
	CauseCode     string
}

type DataNotFoundError struct {
	*ErrorModel
}

func NewDataNotFoundError(message string) *DataNotFoundError {
	model := NewErrorModel(tokens.ErrorCodeNotFound, message, "", nil, nil, nil, "", "")
	model.Name = "DataNotFoundError"
	return &DataNotFoundError{ErrorModel: model}
}

type DataConflictError struct {
	*ErrorModel
}

func NewDataConflictError(message string) *DataConflictError {
	model := NewErrorModel(tokens.ErrorCodeConflict, message, "", nil, nil, nil, "", "")
	model.Name = "DataConflictError"
	return &DataConflictError{ErrorModel: model}
}

type DataDatabaseError struct {
	*ErrorModel
}

func NewDataDatabaseError(message string) *DataDatabaseError {
	model := NewErrorModel(tokens.ErrorCodeDatabaseError, message, "", nil, nil, nil, "", "")
	model.Name = "DataDatabaseError"
	return &DataDatabaseError{ErrorModel: model}
}
