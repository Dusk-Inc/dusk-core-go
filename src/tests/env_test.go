package tests

import (
	"reflect"
	"testing"

	"github.com/dusk-inc/dusk-ocean/repos/libs/dusk-core-go/src/functions"
)

func strPointer(input string) *string {
	return &input
}

func TestDomain__ReadBoolean__TrueString(t *testing.T) {
	if !functions.ReadBoolean(strPointer("true"), false) {
		t.Fatal("expected true")
	}
}

func TestBoundary__ReadBoolean__UndefinedUsesFallback(t *testing.T) {
	if !functions.ReadBoolean(nil, true) {
		t.Fatal("expected fallback true")
	}
}

func TestComplement__ReadBoolean__NonTrueStringFalse(t *testing.T) {
	if functions.ReadBoolean(strPointer("yes"), true) {
		t.Fatal("expected false")
	}
}

func TestDomain__ReadNumber__PositiveIntString(t *testing.T) {
	if functions.ReadNumber(strPointer("42"), 7) != 42 {
		t.Fatal("expected 42")
	}
}

func TestBoundary__ReadNumber__UndefinedUsesFallback(t *testing.T) {
	if functions.ReadNumber(nil, 7) != 7 {
		t.Fatal("expected fallback 7")
	}
}

func TestComplement__ReadNumber__InvalidUsesFallback(t *testing.T) {
	if functions.ReadNumber(strPointer("0"), 7) != 7 {
		t.Fatal("expected fallback for zero")
	}
	if functions.ReadNumber(strPointer("-2"), 7) != 7 {
		t.Fatal("expected fallback for negative")
	}
	if functions.ReadNumber(strPointer("abc"), 7) != 7 {
		t.Fatal("expected fallback for invalid")
	}
}

func TestDomain__NormalizePEM__EscapedNewlines(t *testing.T) {
	value := functions.NormalizePEM(strPointer("a\\nb"))
	if value == nil || *value != "a\nb" {
		t.Fatalf("expected normalized pem, got %v", value)
	}
}

func TestBoundary__NormalizePEM__UndefinedReturnsNil(t *testing.T) {
	if functions.NormalizePEM(nil) != nil {
		t.Fatal("expected nil")
	}
}

func TestDomain__NormalizeStringList__NormalizesDeduplicatesSorts(t *testing.T) {
	result := functions.NormalizeStringList([]string{" b ", "a", "a", ""})
	if !reflect.DeepEqual(result, []string{"a", "b"}) {
		t.Fatalf("expected [a b], got %v", result)
	}
}

func TestDomain__ReadCSVList__ReturnsNormalizedList(t *testing.T) {
	result := functions.ReadCSVList(strPointer("b, a, a"), []string{"x"})
	if !reflect.DeepEqual(result, []string{"a", "b"}) {
		t.Fatalf("expected [a b], got %v", result)
	}
}

func TestBoundary__ReadCSVList__FallbackCopy(t *testing.T) {
	fallback := []string{"x", "y"}
	result := functions.ReadCSVList(nil, fallback)
	if !reflect.DeepEqual(result, fallback) {
		t.Fatalf("expected %v, got %v", fallback, result)
	}
	result[0] = "z"
	if fallback[0] == "z" {
		t.Fatal("expected copy, got shared slice")
	}
}
