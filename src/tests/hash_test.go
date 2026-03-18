package tests

import (
	"encoding/hex"
	"testing"

	"github.com/dusk-inc/dusk-ocean/repos/libs/dusk-core-go/src/functions"
)

func TestDomain__ComputeSHA256__MatchesKnownVector(t *testing.T) {
	input := []byte("hello")
	result := functions.ComputeSHA256(input)
	expected := "2cf24dba5fb0a30e26e83b2ac5b9e29e1b161e5c1fa7425e73043362938b9824"
	if hex.EncodeToString(result) != expected {
		t.Fatalf("expected %s, got %s", expected, hex.EncodeToString(result))
	}
}

func TestDomain__ComputeSHA256__EmptyInput(t *testing.T) {
	result := functions.ComputeSHA256([]byte{})
	expected := "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"
	if hex.EncodeToString(result) != expected {
		t.Fatalf("expected %s, got %s", expected, hex.EncodeToString(result))
	}
}

func TestDomain__ComputeHMACSHA256__MatchesKnownVector(t *testing.T) {
	key := []byte("key")
	data := []byte("The quick brown fox jumps over the lazy dog")
	result := functions.ComputeHMACSHA256(key, data)
	expected := "f7bc83f430538424b13298e6aa6fb143ef4d59a14946175997479dbc2d1a3cd8"
	if hex.EncodeToString(result) != expected {
		t.Fatalf("expected %s, got %s", expected, hex.EncodeToString(result))
	}
}

func TestBoundary__ComputeHMACSHA256__EmptyKeyAndData(t *testing.T) {
	result := functions.ComputeHMACSHA256([]byte{}, []byte{})
	if len(result) != 32 {
		t.Fatalf("expected 32 bytes, got %d", len(result))
	}
}
