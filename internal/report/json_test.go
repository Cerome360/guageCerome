package report

import (
	"bytes"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/posture-sec/guage/internal/model"
)

type failingWriter struct {
	err error
}

func (f failingWriter) Write([]byte) (int, error) {
	return 0, f.err
}

func TestJSONBoundaryAndRepresentative(t *testing.T) {
	t.Parallel()

	t.Run("writer error is returned", func(t *testing.T) {
		t.Parallel()
		wantErr := errors.New("disk full")
		err := JSON(failingWriter{err: wantErr}, model.Report{ToolVersion: "0.0.0-test"})
		if !errors.Is(err, wantErr) {
			t.Fatalf("JSON() error = %v, want %v", err, wantErr)
		}
	})

	t.Run("zero report renders valid indented envelope with empty accounts array", func(t *testing.T) {
		t.Parallel()
		var buf bytes.Buffer
		if err := JSON(&buf, model.Report{}); err != nil {
			t.Fatalf("JSON(zero) error = %v, want nil", err)
		}
		raw := buf.String()
		if !strings.HasSuffix(raw, "\n") {
			t.Fatalf("JSON output does not end with newline: %q", raw)
		}
		if !strings.Contains(raw, "\n  \"schema_version\": 1,") {
			t.Fatalf("JSON output missing two-space indented schema_version:\n%s", raw)
		}
		var top map[string]json.RawMessage
		if err := json.Unmarshal(buf.Bytes(), &top); err != nil {
			t.Fatalf("output is not valid JSON: %v\n%s", err, raw)
		}
		if got := strings.TrimSpace(string(top["accounts"])); got != "[]" {
			t.Fatalf("accounts = %s, want []", got)
		}
		var limits string
		if err := json.Unmarshal(top["limits"], &limits); err != nil {
			t.Fatalf("unmarshal limits: %v", err)
		}
		if limits != Limits {
			t.Fatalf("limits = %q, want %q", limits, Limits)
		}
	})

	t.Run("html characters are not escaped", func(t *testing.T) {
		t.Parallel()
		r := model.Report{
			ToolVersion: "v1<alpha>&beta>",
			Network:     "Test SDF Network ; September 2015",
		}
		var buf bytes.Buffer
		if err := JSON(&buf, r); err != nil {
			t.Fatalf("JSON() error = %v, want nil", err)
		}
		out := buf.String()
		if !strings.Contains(out, `"tool_version": "v1<alpha>&beta>"`) {
			t.Fatalf("JSON escaped HTML characters:\n%s", out)
		}
		if strings.Contains(out, `\u003c`) || strings.Contains(out, `\u003e`) || strings.Contains(out, `\u0026`) {
			t.Fatalf("JSON contains HTML unicode escapes:\n%s", out)
		}
	})

	t.Run("representative report encodes envelope, sanitized fields and sorted findings", func(t *testing.T) {
		t.Parallel()
		input := model.Report{
			ToolVersion: "0.2.0\x1b[31m",
			Network:     "Test SDF Network ; September 2015",
			Ledger:      123456,
			Accounts: []model.AccountReport{{
				Snapshot: model.AccountSnapshot{
					ID:         accountOne,
					Network:    "Test SDF Network ; September 2015",
					Endpoint:   "https://horizon-testnet.stellar.org",
					Ledger:     123456,
					Sequence:   "42",
					Thresholds: model.Thresholds{Low: 1, Medium: 2, High: 2},
					Signers: []model.Signer{
						{Key: accountOne, Type: model.SignerEd25519, Weight: 1},
					},
					HomeDomain: "example.com",
				},
				Findings: []model.Finding{
					model.NewFinding("flag-drift", model.SevInfo, accountOne, "info message", "ev-info"),
					model.NewFinding("sig-single-key-high", model.SevHigh, accountOne, "high message", "ev-high"),
				},
			}},
			ExitCode: model.ExitFindings,
		}
		var buf bytes.Buffer
		if err := JSON(&buf, input); err != nil {
			t.Fatalf("JSON() error = %v, want nil", err)
		}
		var decoded struct {
			SchemaVersion int    `json:"schema_version"`
			ToolVersion   string `json:"tool_version"`
			Network       string `json:"network"`
			Ledger        uint32 `json:"ledger"`
			Accounts      []struct {
				Findings []struct {
					RuleID   string `json:"rule_id"`
					Severity string `json:"severity"`
				} `json:"findings"`
			} `json:"accounts"`
			ExitCode int    `json:"exit_code"`
			Limits   string `json:"limits"`
		}
		if err := json.Unmarshal(buf.Bytes(), &decoded); err != nil {
			t.Fatalf("unmarshal JSON output: %v\n%s", err, buf.String())
		}
		if decoded.SchemaVersion != SchemaVersion {
			t.Fatalf("schema_version = %d, want %d", decoded.SchemaVersion, SchemaVersion)
		}
		if decoded.ToolVersion != "0.2.0" {
			t.Fatalf("tool_version = %q, want %q", decoded.ToolVersion, "0.2.0")
		}
		if decoded.Ledger != 123456 {
			t.Fatalf("ledger = %d, want 123456", decoded.Ledger)
		}
		if decoded.ExitCode != int(model.ExitFindings) {
			t.Fatalf("exit_code = %d, want %d", decoded.ExitCode, model.ExitFindings)
		}
		if decoded.Limits != Limits {
			t.Fatalf("limits = %q, want %q", decoded.Limits, Limits)
		}
		if len(decoded.Accounts) != 1 || len(decoded.Accounts[0].Findings) != 2 {
			t.Fatalf("unexpected decoded accounts/findings: %+v", decoded.Accounts)
		}
		if decoded.Accounts[0].Findings[0].Severity != "high" || decoded.Accounts[0].Findings[1].Severity != "info" {
			t.Fatalf("findings not sorted by severity: %+v", decoded.Accounts[0].Findings)
		}
		if input.ToolVersion != "0.2.0\x1b[31m" {
			t.Fatalf("JSON mutated caller input ToolVersion to %q", input.ToolVersion)
		}
	})
}

func TestPrepareBoundaryAndRepresentative(t *testing.T) {
	t.Parallel()

	t.Run("zero report yields non-nil empty accounts slice", func(t *testing.T) {
		t.Parallel()
		got := prepare(model.Report{})
		if got.Accounts == nil {
			t.Fatal("prepare(zero).Accounts is nil, want empty slice")
		}
		if len(got.Accounts) != 0 {
			t.Fatalf("len(prepare(zero).Accounts) = %d, want 0", len(got.Accounts))
		}
	})

	t.Run("nil collections become non-nil empty slices while nil data and facts stay nil", func(t *testing.T) {
		t.Parallel()
		in := model.Report{
			Accounts: []model.AccountReport{{
				Snapshot: model.AccountSnapshot{ID: accountOne},
			}},
		}
		got := prepare(in)
		ar := got.Accounts[0]
		if ar.Snapshot.Signers == nil || len(ar.Snapshot.Signers) != 0 {
			t.Fatalf("Signers = %#v, want non-nil empty slice", ar.Snapshot.Signers)
		}
		if ar.Snapshot.Balances == nil || len(ar.Snapshot.Balances) != 0 {
			t.Fatalf("Balances = %#v, want non-nil empty slice", ar.Snapshot.Balances)
		}
		if ar.Findings == nil || len(ar.Findings) != 0 {
			t.Fatalf("Findings = %#v, want non-nil empty slice", ar.Findings)
		}
		if ar.Snapshot.Data != nil {
			t.Fatalf("Data = %#v, want nil", ar.Snapshot.Data)
		}
		if ar.Facts != nil {
			t.Fatalf("Facts = %#v, want nil", ar.Facts)
		}
	})

	t.Run("representative input returns detached sanitized copy with sorted findings", func(t *testing.T) {
		t.Parallel()
		declaredDomain := "declared.example\x1b[31m"
		declaredCoord := "coord.example\u200b"
		identityVersion := "v1\u202e"

		in := model.Report{
			ToolVersion: "0.2.0\x1b[31m",
			Network:     "testnet\u200b",
			Ledger:      99,
			Accounts: []model.AccountReport{{
				Snapshot: model.AccountSnapshot{
					ID:         accountOne + "\x1b[0m",
					Network:    "testnet\x07",
					Endpoint:   "https://horizon-testnet.stellar.org\u202e",
					Sequence:   "100\x1b[31m",
					HomeDomain: "example.com\x1b[31m",
					Sponsor:    "sponsor\x1b]0;title\x07",
					Data:       map[string]string{"k\u200b": "v\x1b[31m"},
					Signers: []model.Signer{
						{Key: accountOne + "\u200b", Type: model.SignerType(string(model.SignerEd25519) + "\x07"), Weight: 2, Sponsor: "sp\x1b[31m"},
					},
					Balances: []model.Balance{
						{AssetCode: "USDC\x1b[31m", AssetIssuer: accountTwo + "\u202e", IsAuthorized: true},
					},
				},
				Facts: &model.AccountFacts{
					Declared: &model.DeclaredFacts{
						Name:        "ops\x1b[31m",
						Role:        model.Role("treasury\u200b"),
						HomeDomain:  &declaredDomain,
						Coordinator: &declaredCoord,
					},
					Identity: &model.IdentityFacts{
						HomeDomain: "example.com\x1b[31m",
						Step:       "ok\u200b",
						Detail:     "clean\x07",
						Version:    &identityVersion,
						Accounts:   []string{accountOne + "\x1b[31m"},
					},
					Coordinator: &model.CoordinatorFact{
						DataKey: "config.multisig.coordinator\u200b",
						Domain:  "coord.example\x1b[31m",
						Valid:   true,
					},
					Trustlines: []model.TrustlineFact{
						{AssetCode: "USDC\u200b", AssetIssuer: accountTwo + "\x1b[31m", IssuerStatus: "ok\x07"},
					},
				},
				Findings: []model.Finding{
					{RuleID: "rule-info\u200b", Severity: model.SevInfo, Account: accountOne + "\x07", Message: "m1\x1b[31m", Evidence: "e1\u202e", Fingerprint: "fp1\x07"},
					{RuleID: "rule-high\x1b[31m", Severity: model.SevHigh, Account: accountOne + "\u200b", Message: "m2\x07", Evidence: "e2\x1b[31m", Fingerprint: "fp2\u202e"},
					{RuleID: "rule-warn\u202e", Severity: model.SevWarn, Account: accountOne, Message: "m3", Evidence: "e3", Fingerprint: "fp3"},
				},
				Skipped: "reason\x1b[31m",
			}},
			ExitCode: model.ExitFindings,
		}

		got := prepare(in)

		if got.ToolVersion != "0.2.0" || got.Network != "testnet" {
			t.Fatalf("top-level strings not sanitized: version=%q network=%q", got.ToolVersion, got.Network)
		}
		ar := got.Accounts[0]
		if ar.Snapshot.ID != accountOne || ar.Snapshot.Network != "testnet" ||
			ar.Snapshot.Endpoint != "https://horizon-testnet.stellar.org" ||
			ar.Snapshot.Sequence != "100" || ar.Snapshot.HomeDomain != "example.com" ||
			ar.Snapshot.Sponsor != "sponsor" || ar.Skipped != "reason" {
			t.Fatalf("snapshot/account fields not sanitized: %+v", ar.Snapshot)
		}
		if ar.Snapshot.Data["k"] != "v" || len(ar.Snapshot.Data) != 1 {
			t.Fatalf("Data not sanitized: %#v", ar.Snapshot.Data)
		}
		if ar.Snapshot.Signers[0].Key != accountOne || ar.Snapshot.Signers[0].Type != model.SignerEd25519 || ar.Snapshot.Signers[0].Sponsor != "sp" {
			t.Fatalf("Signer not sanitized: %+v", ar.Snapshot.Signers[0])
		}
		if ar.Snapshot.Balances[0].AssetCode != "USDC" || ar.Snapshot.Balances[0].AssetIssuer != accountTwo {
			t.Fatalf("Balance not sanitized: %+v", ar.Snapshot.Balances[0])
		}
		if ar.Facts.Declared.Name != "ops" || ar.Facts.Declared.Role != model.RoleTreasury ||
			*ar.Facts.Declared.HomeDomain != "declared.example" || *ar.Facts.Declared.Coordinator != "coord.example" {
			t.Fatalf("Declared facts not sanitized: %+v", ar.Facts.Declared)
		}
		if ar.Facts.Identity.HomeDomain != "example.com" || ar.Facts.Identity.Step != "ok" ||
			ar.Facts.Identity.Detail != "clean" || *ar.Facts.Identity.Version != "v1" ||
			ar.Facts.Identity.Accounts[0] != accountOne {
			t.Fatalf("Identity facts not sanitized: %+v", ar.Facts.Identity)
		}
		if ar.Facts.Coordinator.DataKey != "config.multisig.coordinator" || ar.Facts.Coordinator.Domain != "coord.example" {
			t.Fatalf("Coordinator facts not sanitized: %+v", ar.Facts.Coordinator)
		}
		if ar.Facts.Trustlines[0].AssetCode != "USDC" || ar.Facts.Trustlines[0].AssetIssuer != accountTwo || ar.Facts.Trustlines[0].IssuerStatus != "ok" {
			t.Fatalf("Trustline facts not sanitized: %+v", ar.Facts.Trustlines[0])
		}
		if len(ar.Findings) != 3 ||
			ar.Findings[0].Severity != model.SevHigh || ar.Findings[0].RuleID != "rule-high" ||
			ar.Findings[1].Severity != model.SevWarn || ar.Findings[1].RuleID != "rule-warn" ||
			ar.Findings[2].Severity != model.SevInfo || ar.Findings[2].RuleID != "rule-info" {
			t.Fatalf("Findings not sorted and sanitized: %+v", ar.Findings)
		}

		// Verify caller's input was not mutated and slices/maps/pointers are detached.
		if in.Accounts[0].Findings[0].Severity != model.SevInfo {
			t.Fatalf("prepare reordered caller's Findings slice")
		}
		if in.ToolVersion != "0.2.0\x1b[31m" || *in.Accounts[0].Facts.Declared.HomeDomain != "declared.example\x1b[31m" {
			t.Fatal("prepare mutated caller's input strings")
		}
		ar.Snapshot.Data["k"] = "mutated"
		if in.Accounts[0].Snapshot.Data["k\u200b"] != "v\x1b[31m" {
			t.Fatal("mutating prepared Data affected caller's Data map")
		}
		*ar.Facts.Declared.HomeDomain = "mutated"
		if declaredDomain != "declared.example\x1b[31m" {
			t.Fatal("mutating prepared Declared.HomeDomain affected caller's string")
		}
	})
}

func TestSanitizePointerBoundaryAndRepresentative(t *testing.T) {
	t.Parallel()

	t.Run("nil returns nil", func(t *testing.T) {
		t.Parallel()
		if got := sanitizePointer(nil); got != nil {
			t.Fatalf("sanitizePointer(nil) = %q, want nil", *got)
		}
	})

	cases := []struct {
		name string
		in   string
		want string
	}{
		{name: "empty string", in: "", want: ""},
		{name: "only hostile controls", in: "\x1b[31m\u202e\u200b\x1b]0;title\x07", want: ""},
		{name: "clean representative value", in: "https://horizon-testnet.stellar.org", want: "https://horizon-testnet.stellar.org"},
		{name: "mixed text and controls", in: "issuer\x1b]0;title\x07\u200b-1", want: "issuer-1"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			raw := tc.in
			got := sanitizePointer(&raw)
			if got == nil {
				t.Fatalf("sanitizePointer(%q) = nil, want non-nil pointer", tc.in)
			}
			if got == &raw {
				t.Fatalf("sanitizePointer(%q) aliased caller pointer", tc.in)
			}
			if *got != tc.want {
				t.Fatalf("*sanitizePointer(%q) = %q, want %q", tc.in, *got, tc.want)
			}
			if raw != tc.in {
				t.Fatalf("sanitizePointer mutated caller string from %q to %q", tc.in, raw)
			}
		})
	}
}
