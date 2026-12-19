package policy

import "testing"

func TestNonAcceptableBoundary(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name string
		rule string
		want bool
	}{
		{"empty rule", "", false},
		{"whitespace only", " ", false},
		{"unknown rule", "unknown-rule", false},
		{"case mismatch on non-acceptable rule", "ACCT-MISSING", false},
		{"whitespace padded non-acceptable rule", " acct-missing ", false},
		{"near miss suffix", "acct-missing-extra", false},
		{"acceptable flag-drift", "flag-drift", false},
		{"acceptable sig-single-key-high", "sig-single-key-high", false},
		{"acceptable id-no-home-domain", "id-no-home-domain", false},
		{"acceptable id-multisig-coordinator-unexpected", "id-multisig-coordinator-unexpected", false},
		{"non-acceptable acct-missing", "acct-missing", true},
		{"non-acceptable acct-network-mismatch", "acct-network-mismatch", true},
		{"non-acceptable sig-threshold-unreachable", "sig-threshold-unreachable", true},
		{"non-acceptable src-disagreement", "src-disagreement", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if got := nonAcceptable(tc.rule); got != tc.want {
				t.Errorf("nonAcceptable(%q) = %t, want %t", tc.rule, got, tc.want)
			}
		})
	}
}
