package core

import "testing"

func TestShortIDIsUniqueWithinADay(t *testing.T) {
	a := NewSession("echo", "", "/tmp")
	b := NewSession("echo", "", "/tmp")
	if a.ShortID() == b.ShortID() {
		t.Fatalf("session ids share the same short form: %q", a.ShortID())
	}
	if len(a.ShortID()) != 6 {
		t.Fatalf("short id = %q, want the 6-character random suffix", a.ShortID())
	}
}

func TestShortIDFallsBackForUnexpectedIDs(t *testing.T) {
	if got := (Session{ID: "short"}).ShortID(); got != "short" {
		t.Fatalf("ShortID() = %q, want %q", got, "short")
	}
}
