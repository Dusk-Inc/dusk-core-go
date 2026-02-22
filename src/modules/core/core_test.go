package core

import "testing"

func TestDomain__ModuleName__IsNotEmpty(t *testing.T) {
	if ModuleName == "" {
		t.Fatal("expected ModuleName to be non-empty")
	}
}
