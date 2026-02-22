package tests

import (
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/dusk-inc/dusk-ocean/repos/libs/dusk-core-go/src/functions"
	"github.com/dusk-inc/dusk-ocean/repos/libs/dusk-core-go/src/models"
)

func makeResponse(contentType string, status int, body string) *http.Response {
	return &http.Response{
		StatusCode: status,
		Header:     http.Header{"Content-Type": []string{contentType}},
		Body:       io.NopCloser(strings.NewReader(body)),
	}
}

func TestDomain__ParseAPIErrorBody__ParsesJSONErrorShape(t *testing.T) {
	response := makeResponse("application/json", 400, `{"error":"BAD_INPUT","message":"invalid"}`)
	payload := functions.ParseAPIErrorBody(response)
	if payload.Code != "BAD_INPUT" || payload.Message != "invalid" {
		t.Fatalf("unexpected payload: %+v", payload)
	}
}

func TestBoundary__ParseAPIErrorBody__NonJSONReturnsEmpty(t *testing.T) {
	response := makeResponse("text/plain", 400, "invalid")
	payload := functions.ParseAPIErrorBody(response)
	if payload.Code != "" || payload.Message != "" {
		t.Fatalf("expected empty payload, got %+v", payload)
	}
}

func TestDomain__MakeAPIError__UsesPayloadValues(t *testing.T) {
	response := makeResponse("application/json", 401, `{"error":"UNAUTHORIZED","message":"No token"}`)
	actual := functions.MakeAPIError(response, func(input models.APIErrorInput) error {
		return fmt.Errorf("%s|%s|%d", input.Code, input.Message, input.Status)
	}, "FALLBACK", "Request failed.")
	if actual == nil || actual.Error() != "UNAUTHORIZED|No token|401" {
		t.Fatalf("unexpected error value: %v", actual)
	}
}

func TestComplement__MakeAPIError__UsesFallbackWhenBodyMissing(t *testing.T) {
	response := makeResponse("application/json", 503, `{}`)
	actual := functions.MakeAPIError(response, func(input models.APIErrorInput) error {
		return fmt.Errorf("%s|%s|%d", input.Code, input.Message, input.Status)
	}, "FALLBACK", "fallback msg")
	if actual == nil || actual.Error() != "FALLBACK|fallback msg|503" {
		t.Fatalf("unexpected error value: %v", actual)
	}
}
