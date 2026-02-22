package tests

import (
	"reflect"
	"testing"

	"github.com/dusk-inc/dusk-ocean/repos/libs/dusk-core-go/src/functions"
)

func TestDomain__ToUTF8__EncodesBytes(t *testing.T) {
	bytes := functions.ToUTF8("hi")
	if !reflect.DeepEqual(bytes, []byte{104, 105}) {
		t.Fatalf("expected [104 105], got %v", bytes)
	}
}

func TestDomain__Hex__RoundTrips(t *testing.T) {
	bytes := []byte{1, 2, 255}
	hex := functions.ToHex(bytes)
	if hex != "0102ff" {
		t.Fatalf("expected 0102ff, got %s", hex)
	}
	decoded, err := functions.FromHex(hex, functions.HexOptions{})
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}
	if !reflect.DeepEqual(decoded, bytes) {
		t.Fatalf("expected %v, got %v", bytes, decoded)
	}
}

func TestBoundary__HexExpectedLength__Enforced(t *testing.T) {
	expectedLength := 4
	_, err := functions.FromHex("00", functions.HexOptions{Label: "hex", ExpectedLength: &expectedLength})
	if err == nil || err.Error() != "hex must be 4 hex characters." {
		t.Fatalf("expected length error, got %v", err)
	}
}

func TestChaos__HexInvalid__Throws(t *testing.T) {
	_, err := functions.FromHex("zz", functions.HexOptions{Label: "hex"})
	if err == nil || err.Error() != "hex is not valid hex." {
		t.Fatalf("expected invalid hex error, got %v", err)
	}
}

func TestDomain__Base64__RoundTrips(t *testing.T) {
	bytes := []byte{72, 105}
	encoded := functions.ToBase64(bytes)
	decoded, err := functions.FromBase64(encoded)
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}
	if !reflect.DeepEqual(decoded, bytes) {
		t.Fatalf("expected %v, got %v", bytes, decoded)
	}
}

func TestDomain__Base64URL__RoundTrips(t *testing.T) {
	input := "{\"a\":\"+/=\"}"
	encoded := functions.ToBase64URL(input)
	decoded, err := functions.FromBase64URL(encoded)
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}
	if decoded != input {
		t.Fatalf("expected %s, got %s", input, decoded)
	}
}

func TestDomain__ConcatBytes__Concats(t *testing.T) {
	combined := functions.ConcatBytes([]byte{1, 2}, []byte{3})
	if !reflect.DeepEqual(combined, []byte{1, 2, 3}) {
		t.Fatalf("expected [1 2 3], got %v", combined)
	}
}

func TestBoundary__CloneBytes__ReturnsCopy(t *testing.T) {
	raw := []byte{1, 2, 3, 4}
	view := raw[1:3]
	copyBuffer := functions.CloneBytes(view)
	if !reflect.DeepEqual(copyBuffer, []byte{2, 3}) {
		t.Fatalf("expected [2 3], got %v", copyBuffer)
	}
	view[0] = 9
	if reflect.DeepEqual(copyBuffer, view) {
		t.Fatal("expected returned bytes to be an immutable copy")
	}
}
