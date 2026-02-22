package functions

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"strings"

	"github.com/dusk-inc/dusk-ocean/repos/libs/dusk-core-go/src/models"
)

func ParseAPIErrorBody(response *http.Response) models.APIErrorPayload {
	if response == nil || response.Header == nil {
		return models.APIErrorPayload{}
	}

	contentType := response.Header.Get("content-type")
	if !strings.Contains(strings.ToLower(contentType), "application/json") {
		return models.APIErrorPayload{}
	}
	if response.Body == nil {
		return models.APIErrorPayload{}
	}

	payload, readError := io.ReadAll(response.Body)
	response.Body = io.NopCloser(bytes.NewReader(payload))
	if readError != nil {
		return models.APIErrorPayload{}
	}

	var decoded map[string]any
	if unmarshalError := json.Unmarshal(payload, &decoded); unmarshalError != nil {
		return models.APIErrorPayload{}
	}

	errorCode, _ := decoded["error"].(string)
	message, _ := decoded["message"].(string)

	return models.APIErrorPayload{Code: errorCode, Message: message}
}

func MakeAPIError(
	response *http.Response,
	factory models.APIErrorFactory,
	fallbackCode string,
	fallbackMessage string,
) error {
	payload := ParseAPIErrorBody(response)
	code := payload.Code
	if code == "" {
		code = fallbackCode
	}
	message := payload.Message
	if message == "" {
		if fallbackMessage != "" {
			message = fallbackMessage
		} else {
			message = "Request failed."
		}
	}
	status := 0
	if response != nil {
		status = response.StatusCode
	}
	return factory(models.APIErrorInput{Code: code, Message: message, Status: status})
}
