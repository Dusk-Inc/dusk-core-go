package tests

import (
	"reflect"
	"testing"

	"github.com/dusk-inc/dusk-ocean/repos/libs/dusk-core-go/src/functions"
)

func TestDomain__SortJSON__SortsObjectKeys(t *testing.T) {
	input := map[string]any{"b": 2, "a": 1}
	actual := functions.SortJSON(input)
	expected := map[string]any{"a": 1, "b": 2}
	if !reflect.DeepEqual(actual, expected) {
		t.Fatalf("expected %v, got %v", expected, actual)
	}
}

func TestDomain__SortJSON__SortsNestedRecursively(t *testing.T) {
	input := map[string]any{"b": map[string]any{"d": 4, "c": 3}, "a": []any{"z", "y"}}
	actual := functions.SortJSON(input)
	expected := map[string]any{"a": []any{"z", "y"}, "b": map[string]any{"c": 3, "d": 4}}
	if !reflect.DeepEqual(actual, expected) {
		t.Fatalf("expected %v, got %v", expected, actual)
	}
}

func TestBoundary__SortJSON__ArrayMapsItems(t *testing.T) {
	input := []any{map[string]any{"b": 2, "a": 1}}
	actual := functions.SortJSON(input)
	expected := []any{map[string]any{"a": 1, "b": 2}}
	if !reflect.DeepEqual(actual, expected) {
		t.Fatalf("expected %v, got %v", expected, actual)
	}
}

func TestComplement__SortJSON__PrimitivePassThrough(t *testing.T) {
	if functions.SortJSON(42) != 42 {
		t.Fatal("expected primitive passthrough")
	}
}

func TestDomain__MakeCanonicalJSON__StringifiesSorted(t *testing.T) {
	input := map[string]any{"b": 2, "a": 1}
	actual, err := functions.MakeCanonicalJSON(input)
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}
	if actual != "{\"a\":1,\"b\":2}" {
		t.Fatalf("expected canonical json, got %s", actual)
	}
}
