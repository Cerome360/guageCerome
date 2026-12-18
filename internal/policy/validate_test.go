package policy

import "testing"

func TestValidRuleIDBoundaries(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name string
		rule string
		want bool
	}{
		// Boundary inputs that must be rejected.
		{"empty string", "", false},
		{"no hyphen", "flagdrift", false},
		{"single character", "a", false},
		{"hyphen only", "-", false},
		{"leading hyphen", "-flag-drift", false},
		{"trailing hyphen", "flag-drift-", false},
		{"wildcard asterisk", "flag-*", false},
		{"wildcard question", "flag-?", false},
		{"bracket open", "flag-[a]", false},
		{"embedded space", "flag drift", false},
		{"trailing space", "flag-drift ", false},
		{"embedded tab", "flag-\tdrift", false},
		{"uppercase prefix", "Flag-drift", false},
		{"uppercase body", "flag-DRIFT", false},
		{"underscore separator", "flag_drift", false},
		{"dot separator", "flag.drift", false},
		{"slash character", "flag/drift", false},
		{"newline character", "flag-drift\n", false},
		{"non-ascii letter", "flag-dr\u00e9", false},

		// Representative valid inputs.
		{"minimal two-letter", "a-b", true},
		{"minimal with digit", "a-0", true},
		{"digits only around hyphen", "0-9", true},
		{"two-segment catalog rule", "flag-drift", true},
		{"multi-segment catalog rule", "sig-threshold-unreachable", true},
		{"catalog rule with digits", "id-sep29-memo-required", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if got := validRuleID(tc.rule); got != tc.want {
				t.Fatalf("validRuleID(%q) = %v, want %v", tc.rule, got, tc.want)
			}
		})
	}
}

func TestAcceptableBoundaries(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name string
		rule string
		want bool
	}{
		// Boundary inputs: non-acceptable structural rules must return false.
		{"acct-missing", "acct-missing", false},
		{"acct-network-mismatch", "acct-network-mismatch", false},
		{"sig-threshold-unreachable", "sig-threshold-unreachable", false},
		{"src-disagreement", "src-disagreement", false},

		// Exact-match boundary checks around non-acceptable IDs.
		{"empty string", "", true},
		{"uppercase non-acceptable", "ACCT-MISSING", true},
		{"leading space on non-acceptable", " acct-missing", true},
		{"trailing space on non-acceptable", "acct-missing ", true},
		{"prefix of non-acceptable", "acct-miss", true},

		// Representative acceptable rules must return true.
		{"flag-drift", "flag-drift", true},
		{"thr-drift", "thr-drift", true},
		{"sig-single-key-high", "sig-single-key-high", true},
		{"id-toml-unreachable", "id-toml-unreachable", true},
		{"id-multisig-coordinator-unexpected", "id-multisig-coordinator-unexpected", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if got := Acceptable(tc.rule); got != tc.want {
				t.Fatalf("Acceptable(%q) = %v, want %v", tc.rule, got, tc.want)
			}
		})
	}
}
