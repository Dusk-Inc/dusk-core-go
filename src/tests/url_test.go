package tests

import (
	"testing"

	"github.com/dusk-inc/dusk-ocean/repos/libs/dusk-core-go/src/functions"
)

func TestDomain__ToURL__AbsolutePathReturnedAsIs(t *testing.T) {
	actual, err := functions.ToURL("https://api.example.com/base", "https://other.example.com/p")
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}
	if actual != "https://other.example.com/p" {
		t.Fatalf("expected absolute path passthrough, got %s", actual)
	}
}

func TestDomain__ToURL__LeadingSlashJoinsBasePath(t *testing.T) {
	actual, err := functions.ToURL("https://api.example.com/v1", "/users")
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}
	if actual != "https://api.example.com/v1/users" {
		t.Fatalf("expected https://api.example.com/v1/users, got %s", actual)
	}
}

func TestBoundary__ToURL__RelativePathResolves(t *testing.T) {
	actual, err := functions.ToURL("https://api.example.com/v1", "users")
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}
	if actual != "https://api.example.com/v1/users" {
		t.Fatalf("expected https://api.example.com/v1/users, got %s", actual)
	}
}
