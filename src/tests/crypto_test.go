package tests

import (
	"testing"

	"github.com/dusk-inc/dusk-ocean/repos/libs/dusk-core-go/src/functions"
	"github.com/dusk-inc/dusk-ocean/repos/libs/dusk-core-go/src/tokens"
)

func TestDomain__RandomDigits__ReturnsRequestedLength(t *testing.T) {
	value, err := functions.RandomDigits(6)
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}
	if len(value) != 6 {
		t.Fatalf("expected len 6, got %d", len(value))
	}
	if !tokens.RegexPIN6Digits.MatchString(value) {
		t.Fatalf("expected six digit PIN, got %s", value)
	}
}

func TestComplement__RandomDigits__RejectsNonPositive(t *testing.T) {
	_, err := functions.RandomDigits(0)
	if err == nil {
		t.Fatal("expected validation error")
	}
}

func TestDomain__RandomHex__ReturnsHexWithExpectedLength(t *testing.T) {
	value, err := functions.RandomHex(16)
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}
	if len(value) != 32 {
		t.Fatalf("expected 32 chars, got %d", len(value))
	}
	if !tokens.RegexHex.MatchString(value) {
		t.Fatalf("expected hex value, got %s", value)
	}
}
