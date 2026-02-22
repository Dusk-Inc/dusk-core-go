package sum

import (
	"math"
	"testing"
)

type pair struct {
	a float64
	b float64
}

func makePair(a float64, b float64) pair {
	return pair{a: a, b: b}
}

func TestDomain__CalcSum__ReturnsSum(t *testing.T) {
	input := makePair(2, 3)

	actual, err := CalcSum(input.a, input.b)
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}

	if actual != 5 {
		t.Fatalf("expected 5, got %v", actual)
	}
}

func TestBoundary__CalcSum__ReturnsZero(t *testing.T) {
	input := makePair(0, 0)

	actual, err := CalcSum(input.a, input.b)
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}

	if actual != 0 {
		t.Fatalf("expected 0, got %v", actual)
	}
}

func TestComplement__CalcSum__ReturnsValidationErrorForNaN(t *testing.T) {
	input := makePair(math.NaN(), 1)

	_, err := CalcSum(input.a, input.b)
	if err != ErrSumRequiresFiniteNumbers {
		t.Fatalf("expected ErrSumRequiresFiniteNumbers, got %v", err)
	}
}

func TestChaos__CalcSum__ReturnsValidationErrorForInfinity(t *testing.T) {
	input := makePair(math.Inf(1), 1)

	_, err := CalcSum(input.a, input.b)
	if err != ErrSumRequiresFiniteNumbers {
		t.Fatalf("expected ErrSumRequiresFiniteNumbers, got %v", err)
	}
}

func TestDomain__CalcSum__IsCommutative(t *testing.T) {
	input := makePair(7, 4)

	forward, err := CalcSum(input.a, input.b)
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}

	reverse, err := CalcSum(input.b, input.a)
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}

	if forward != reverse {
		t.Fatalf("expected commutative sum, got %v and %v", forward, reverse)
	}
}
