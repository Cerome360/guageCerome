package model

import (
	"crypto/sha256"
	"encoding/hex"
	"testing"
)

func TestNewFindingBoundary(t *testing.T) {
	t.Parallel()

	t.Run("empty inputs", func(t *testing.T) {
		t.Parallel()
		got := NewFinding("", SevInfo, "", "", "")
		if got.RuleID != "" || got.Account != "" || got.Message != "" || got.Evidence != "" {
			t.Fatalf("unexpected non-empty fields: %+v", got)
		}
		if got.Severity != SevInfo {
			t.Fatalf("Severity = %q, want %q", got.Severity, SevInfo)
		}
		if got.Accepted {
			t.Fatal("Accepted = true, want false")
		}
		if len(got.Fingerprint) != 64 {
			t.Fatalf("Fingerprint length = %d, want 64", len(got.Fingerprint))
		}
		if want := fingerprint("", "", ""); got.Fingerprint != want {
			t.Fatalf("Fingerprint = %q, want %q", got.Fingerprint, want)
		}
	})

	t.Run("representative input", func(t *testing.T) {
		t.Parallel()
		got := NewFinding("sig-single-key-high", SevHigh, "GAAZI4TCR3TY5OJHCTJC2A4QSY6CJWJH5IAJTGKIN2ER7LBNVKOCCWN7", "single key", "weight 1")
		if got.RuleID != "sig-single-key-high" {
			t.Fatalf("RuleID = %q, want sig-single-key-high", got.RuleID)
		}
		if got.Severity != SevHigh {
			t.Fatalf("Severity = %q, want %q", got.Severity, SevHigh)
		}
		if got.Account != "GAAZI4TCR3TY5OJHCTJC2A4QSY6CJWJH5IAJTGKIN2ER7LBNVKOCCWN7" {
			t.Fatalf("Account = %q, unexpected", got.Account)
		}
		if got.Message != "single key" {
			t.Fatalf("Message = %q, want single key", got.Message)
		}
		if got.Evidence != "weight 1" {
			t.Fatalf("Evidence = %q, want weight 1", got.Evidence)
		}
		if got.Accepted {
			t.Fatal("Accepted = true, want false")
		}
		if want := fingerprint(got.RuleID, got.Account, got.Evidence); got.Fingerprint != want {
			t.Fatalf("Fingerprint = %q, want %q", got.Fingerprint, want)
		}
	})
}

func TestSortFindingsBoundary(t *testing.T) {
	t.Parallel()

	t.Run("nil and empty slices", func(t *testing.T) {
		t.Parallel()
		var nilSlice []Finding
		SortFindings(nilSlice)
		if nilSlice != nil {
			t.Fatalf("expected nil slice to remain nil, got %+v", nilSlice)
		}

		empty := []Finding{}
		SortFindings(empty)
		if len(empty) != 0 {
			t.Fatalf("expected empty slice length 0, got %d", len(empty))
		}
	})

	t.Run("representative ordering", func(t *testing.T) {
		t.Parallel()
		fInfo := NewFinding("rule-a", SevInfo, "acct-a", "m", "e1")
		fWarnB := NewFinding("rule-b", SevWarn, "acct-a", "m", "e1")
		fWarnA := NewFinding("rule-a", SevWarn, "acct-a", "m", "e1")
		fHighAcctB := NewFinding("rule-a", SevHigh, "acct-b", "m", "e1")
		fHighAcctA := NewFinding("rule-a", SevHigh, "acct-a", "m", "e1")

		got := []Finding{fInfo, fWarnB, fHighAcctB, fWarnA, fHighAcctA}
		SortFindings(got)

		want := []Finding{fHighAcctA, fHighAcctB, fWarnA, fWarnB, fInfo}
		for i := range want {
			if got[i].Fingerprint != want[i].Fingerprint || got[i].RuleID != want[i].RuleID || got[i].Account != want[i].Account || got[i].Severity != want[i].Severity {
				t.Fatalf("index %d = %+v, want %+v", i, got[i], want[i])
			}
		}
	})
}

func TestFingerprintBoundary(t *testing.T) {
	t.Parallel()

	t.Run("empty inputs", func(t *testing.T) {
		t.Parallel()
		sum := sha256.Sum256([]byte("\x00\x00"))
		want := hex.EncodeToString(sum[:])
		if got := fingerprint("", "", ""); got != want {
			t.Fatalf("fingerprint(\"\", \"\", \"\") = %q, want %q", got, want)
		}
	})

	t.Run("representative inputs", func(t *testing.T) {
		t.Parallel()
		a := fingerprint("rule-1", "acct-1", "alpha  beta")
		b := fingerprint("rule-1", "acct-1", "alpha beta")
		c := fingerprint("rule-2", "acct-1", "alpha beta")
		if a != b {
			t.Fatalf("expected normalized evidence to match: %q != %q", a, b)
		}
		if a == c {
			t.Fatalf("expected different ruleID to produce distinct fingerprint: %q", a)
		}
		if len(a) != 64 {
			t.Fatalf("fingerprint length = %d, want 64", len(a))
		}
	})
}
