package tests

import (
	"errors"
	"reflect"
	"testing"

	"github.com/dusk-inc/dusk-ocean/repos/libs/dusk-core-go/src/functions"
	"github.com/dusk-inc/dusk-ocean/repos/libs/dusk-core-go/src/models"
)

func TestDomain__MapFieldSelectors__MapsSelectedValues(t *testing.T) {
	input := map[string]any{
		"pin": map[string]any{
			"verifierHex": "aa",
			"saltB64":     "bb",
		},
		"metadata": map[string]any{"keep": "yes"},
	}

	output, err := functions.MapFieldSelectors(input, []models.FieldSelector{{"pin", "verifierHex"}, {"pin", "saltB64"}}, func(value any) (any, error) {
		return "sealed:" + value.(string), nil
	})
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}

	expected := map[string]any{
		"pin": map[string]any{
			"verifierHex": "sealed:aa",
			"saltB64":     "sealed:bb",
		},
		"metadata": map[string]any{"keep": "yes"},
	}
	if !reflect.DeepEqual(output, expected) {
		t.Fatalf("expected %v, got %v", expected, output)
	}
}

func TestBoundary__MapFieldSelectors__MissingSelectorSkips(t *testing.T) {
	input := map[string]any{"pin": map[string]any{"verifierHex": "aa"}}
	output, err := functions.MapFieldSelectors(input, []models.FieldSelector{{"pin", "saltB64"}}, func(value any) (any, error) {
		return "sealed:" + value.(string), nil
	})
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}
	if !reflect.DeepEqual(output, input) {
		t.Fatalf("expected unchanged input, got %v", output)
	}
}

func TestComplement__MapFieldSelectors__RootSelectorMapsWholeInput(t *testing.T) {
	input := map[string]any{"value": "plain"}
	output, err := functions.MapFieldSelectors(input, []models.FieldSelector{{}}, func(value any) (any, error) {
		return map[string]any{"wrapped": value}, nil
	})
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}
	expected := map[string]any{"wrapped": input}
	if !reflect.DeepEqual(output, expected) {
		t.Fatalf("expected %v, got %v", expected, output)
	}
}

func TestChaos__MapFieldSelectors__MapperErrorBubblesUp(t *testing.T) {
	input := map[string]any{"value": "plain"}
	_, err := functions.MapFieldSelectors(input, []models.FieldSelector{{"value"}}, func(_ any) (any, error) {
		return nil, errors.New("boom")
	})
	if err == nil || err.Error() != "boom" {
		t.Fatalf("expected boom error, got %v", err)
	}
}

func TestDomain__DataTransformError__SetsTypedFields(t *testing.T) {
	errorModel := models.NewDataTransformError(models.TransformPhaseDecode, "my_service.my_method", "Transform failed.")
	if errorModel.Code != "DATA_TRANSFORM_ERROR" {
		t.Fatalf("expected DATA_TRANSFORM_ERROR, got %s", errorModel.Code)
	}
	if errorModel.Phase != models.TransformPhaseDecode {
		t.Fatalf("expected decode, got %s", errorModel.Phase)
	}
	if errorModel.Target != "my_service.my_method" {
		t.Fatalf("unexpected target: %s", errorModel.Target)
	}
	if errorModel.Error() != "Transform failed." {
		t.Fatalf("unexpected message: %s", errorModel.Error())
	}
}

func TestDomain__ToErrorMessage__ReturnsErrorMessage(t *testing.T) {
	if functions.ToErrorMessage(errors.New("boom")) != "boom" {
		t.Fatal("expected boom")
	}
}

func TestComplement__ToErrorMessage__NonErrorReturnsUnknown(t *testing.T) {
	if functions.ToErrorMessage("boom") != "unknown" {
		t.Fatal("expected unknown")
	}
}

func TestDomain__ToUniqueKeys__Deduplicates(t *testing.T) {
	result := functions.ToUniqueKeys([]string{"a", "b"}, []string{"b", "c"})
	if !reflect.DeepEqual(result, []string{"a", "b", "c"}) {
		t.Fatalf("expected [a b c], got %v", result)
	}
}
