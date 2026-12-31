package domain

import "testing"

func TestIdentity(t *testing.T) {
	if ID("Class", "a", "bc") != ID("Class", "a", "bc") {
		t.Fatal("unstable identity")
	}
	if ID("Class", "a", "bc") == ID("Class", "ab", "c") {
		t.Fatal("ambiguous components")
	}
	if ID("Class", "a") == ID("Interface", "a") {
		t.Fatal("kind must contribute to identity")
	}
}
