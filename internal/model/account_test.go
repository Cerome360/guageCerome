package model

import "testing"

// These tests call the AccountSnapshot accessors and the unexported alias
// matcher directly at their boundaries, so a change to any of them fails a
// focused test rather than only a rule or report that reads them.

const canonicalCoordinatorKey = "config.multisig.coordinator"

func TestHasHomeDomainBoundaries(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name   string
		domain string
		want   bool
	}{
		{"zero value", "", false},
		{"single space", " ", false},
		{"tabs and newlines", "\t\n\r ", false},
		{"no-break space", "\u00a0", false},
		{"next line", "\u0085", false},
		{"plain host", "example.com", true},
		{"padded host", "  example.com\t", true},
		{"single character", "a", true},
		{"zero width space is not whitespace", "\u200b", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			s := AccountSnapshot{HomeDomain: tt.domain}
			if got := s.HasHomeDomain(); got != tt.want {
				t.Fatalf("HasHomeDomain(%q) = %t, want %t", tt.domain, got, tt.want)
			}
		})
	}
}

func TestMultiSigCoordinatorEntryBoundaries(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name        string
		data        map[string]string
		wantKey     string
		wantRaw     string
		wantPresent bool
	}{
		{"empty snapshot", nil, "", "", false},
		{"empty data map", map[string]string{}, "", "", false},
		{"bare suffix has no prefix", map[string]string{".multisig.coordinator": "djE="}, "", "", false},
		{"mixed separators", map[string]string{"a.multisig_coordinator": "djE="}, "", "", false},
		{"canonical with empty value is present", map[string]string{canonicalCoordinatorKey: ""}, canonicalCoordinatorKey, "", true},
		{
			"canonical wins over an earlier alias",
			map[string]string{"a.multisig.coordinator": "YWxpYXM=", canonicalCoordinatorKey: "Y2Fub24="},
			canonicalCoordinatorKey, "Y2Fub24=", true,
		},
		{
			"lexicographically first alias across separators",
			map[string]string{"b.multisig.coordinator": "Yg==", "a/multisig/coordinator": "YQ==", "a_multisig_coordinator": "YV8="},
			"a/multisig/coordinator", "YQ==", true,
		},
		{"single alias", map[string]string{"team:multisig:coordinator": "dGVhbQ=="}, "team:multisig:coordinator", "dGVhbQ==", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			key, raw, present := AccountSnapshot{Data: tt.data}.MultiSigCoordinatorEntry()
			if key != tt.wantKey || raw != tt.wantRaw || present != tt.wantPresent {
				t.Fatalf("MultiSigCoordinatorEntry() = (%q, %q, %t), want (%q, %q, %t)",
					key, raw, present, tt.wantKey, tt.wantRaw, tt.wantPresent)
			}
		})
	}
}

func TestMultiSigCoordinatorBoundaries(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name        string
		data        map[string]string
		wantRaw     string
		wantPresent bool
	}{
		{"empty snapshot", nil, "", false},
		{"unrelated keys only", map[string]string{"config.memo_required": "MQ=="}, "", false},
		{"canonical with empty value is present", map[string]string{canonicalCoordinatorKey: ""}, "", true},
		{"canonical value", map[string]string{canonicalCoordinatorKey: "djE="}, "djE=", true},
		{"alias value", map[string]string{"ops.multisig.coordinator": "b3Bz"}, "b3Bz", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			s := AccountSnapshot{Data: tt.data}
			raw, present := s.MultiSigCoordinator()
			if raw != tt.wantRaw || present != tt.wantPresent {
				t.Fatalf("MultiSigCoordinator() = (%q, %t), want (%q, %t)", raw, present, tt.wantRaw, tt.wantPresent)
			}
			// It must stay a view of MultiSigCoordinatorEntry, not a second lookup.
			_, entryRaw, entryPresent := s.MultiSigCoordinatorEntry()
			if raw != entryRaw || present != entryPresent {
				t.Fatalf("MultiSigCoordinator() = (%q, %t), MultiSigCoordinatorEntry() gives (%q, %t)",
					raw, present, entryRaw, entryPresent)
			}
		})
	}
}

func TestIsCoordinatorAliasKeyBoundaries(t *testing.T) {
	t.Parallel()
	tests := []struct {
		key  string
		want bool
	}{
		{"", false},
		{".multisig.coordinator", false},
		{":multisig:coordinator", false},
		{"_multisig_coordinator", false},
		{"/multisig/coordinator", false},
		{"multisig.coordinator", false},
		{"a.multisig_coordinator", false},
		{"a-multisig-coordinator", false},
		{"a.Multisig.Coordinator", false},
		{"a.multisig.coordinator ", false},
		{"a.multisig.coordinator.x", false},
		{"a.multisig.coordinator", true},
		{"a:multisig:coordinator", true},
		{"a_multisig_coordinator", true},
		{"a/multisig/coordinator", true},
		{"a..multisig.coordinator", true},
		{canonicalCoordinatorKey, true},
	}
	for _, tt := range tests {
		t.Run(tt.key, func(t *testing.T) {
			t.Parallel()
			if got := isCoordinatorAliasKey(tt.key); got != tt.want {
				t.Fatalf("isCoordinatorAliasKey(%q) = %t, want %t", tt.key, got, tt.want)
			}
		})
	}
}
