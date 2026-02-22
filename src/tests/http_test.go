package tests

import (
	"net/http"
	"testing"

	"github.com/dusk-inc/dusk-ocean/repos/libs/dusk-core-go/src/functions"
)

func TestDomain__GetHeaderValue__ReturnsString(t *testing.T) {
	headers := http.Header{"X-Test": []string{"alpha"}}
	value, err := functions.GetHeaderValue(headers, "X-Test")
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}
	if value != "alpha" {
		t.Fatalf("expected alpha, got %s", value)
	}
}

func TestBoundary__GetHeaderValue__MissingHeaderReturnsEmpty(t *testing.T) {
	headers := http.Header{}
	value, err := functions.GetHeaderValue(headers, "X-Test")
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}
	if value != "" {
		t.Fatalf("expected empty value, got %s", value)
	}
}

func TestComplement__GetHeaderValue__MultipleValuesThrows(t *testing.T) {
	headers := http.Header{"X-Test": []string{"alpha", "beta"}}
	_, err := functions.GetHeaderValue(headers, "X-Test")
	if err == nil || err.Error() != "multiple values provided for header: X-Test" {
		t.Fatalf("expected multiple values error, got %v", err)
	}
}
