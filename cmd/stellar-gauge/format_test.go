package main

import "testing"

// TestFormatRejectionBoundary pins the fixed message formatRejection returns.
// The function takes no input, so the boundary case is the call itself: it must
// return the shared non-empty line that names all three accepted formats and
// must not regress to any format-specific wording.
func TestFormatRejectionBoundary(t *testing.T) {
	const want = "--format must be text, json or markdown"
	got := formatRejection()
	if got != want {
		t.Fatalf("formatRejection() = %q, want %q", got, want)
	}
}

// TestFormatRejectionRepresentative pins the representative use of the message:
// repeated calls return the same exact line with no hidden state between them.
func TestFormatRejectionRepresentative(t *testing.T) {
	const want = "--format must be text, json or markdown"
	first := formatRejection()
	second := formatRejection()
	if first != want || second != want {
		t.Fatalf("formatRejection() calls = %q and %q, want %q each time", first, second, want)
	}
}
