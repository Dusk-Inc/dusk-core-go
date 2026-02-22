package tests

import (
	"testing"

	"github.com/dusk-inc/dusk-ocean/repos/libs/dusk-core-go/src/functions"
)

func TestDomain__IsNonEmptyString__ReturnsTrueForNonEmpty(t *testing.T) {
	if !functions.IsNonEmptyString("alpha") {
		t.Fatal("expected true")
	}
}

func TestBoundary__IsNonEmptyString__WhitespaceFalse(t *testing.T) {
	if functions.IsNonEmptyString("   ") {
		t.Fatal("expected false")
	}
}

func TestComplement__IsNonEmptyString__NonStringFalse(t *testing.T) {
	if functions.IsNonEmptyString(42) {
		t.Fatal("expected false")
	}
}
