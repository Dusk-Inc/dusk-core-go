package tests

import (
	"errors"
	"strings"
	"testing"

	"github.com/dusk-inc/dusk-ocean/repos/libs/dusk-core-go/src/functions"
)

type failingReader struct{}

func (failingReader) Read(_ []byte) (int, error) { return 0, errors.New("boom") }

func TestDomain__ReadStreamToBuffer__JoinsData(t *testing.T) {
	result, err := functions.ReadStreamToBuffer(strings.NewReader("hello world"))
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}
	if string(result) != "hello world" {
		t.Fatalf("expected hello world, got %s", string(result))
	}
}

func TestBoundary__ReadStreamToBuffer__NilReaderReturnsEmpty(t *testing.T) {
	result, err := functions.ReadStreamToBuffer(nil)
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}
	if len(result) != 0 {
		t.Fatalf("expected empty buffer, got len %d", len(result))
	}
}

func TestChaos__ReadStreamToBuffer__ReaderError(t *testing.T) {
	_, err := functions.ReadStreamToBuffer(failingReader{})
	if err == nil || err.Error() != "boom" {
		t.Fatalf("expected boom error, got %v", err)
	}
}
