package tests

import (
	"testing"
	"time"

	"github.com/dusk-inc/dusk-ocean/repos/libs/dusk-core-go/src/functions"
)

func TestDomain__ToISO__TimeInput(t *testing.T) {
	value := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	actual, err := functions.ToISO(value)
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}
	if actual != "2026-01-01T00:00:00Z" {
		t.Fatalf("expected canonical UTC iso string, got %s", actual)
	}
}

func TestDomain__ToISO__StringInput(t *testing.T) {
	actual, err := functions.ToISO("2026-01-01T00:00:00.000Z")
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}
	if actual != "2026-01-01T00:00:00Z" {
		t.Fatalf("expected canonical UTC iso string, got %s", actual)
	}
}

func TestBoundary__ToISO__OffsetStringNormalizesToUTC(t *testing.T) {
	actual, err := functions.ToISO("2026-01-01T05:30:00.000+05:30")
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}
	if actual != "2026-01-01T00:00:00Z" {
		t.Fatalf("expected canonical UTC iso string, got %s", actual)
	}
}
