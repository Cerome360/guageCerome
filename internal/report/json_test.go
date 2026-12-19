package report

import (
	"bytes"
	"encoding/json"
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/posture-sec/guage/internal/model"
)

func strPtr(s string) *string { return &s }
func intPtr(n int) *int       { return &n }
func boolPtr(b bool) *bool    { return &b }

func TestPrepareFactsBoundary(t *testing.T) {
	t.Parallel()

	t.Run("nil facts returns nil", func(t *testing.T) {
		t.Parallel()
		if got := prepareFacts(nil); got != nil {
			t.Fatalf("prepareFacts(nil) = %+v, want nil", got)
		}
	})

	t.Run("empty struct preserves nil inner blocks", func(t *testing.T) {
		t.Parallel()
		in := &model.AccountFacts{}
		got := prepareFacts(in)
		if got == nil {
			t.Fatal("prepareFacts(&AccountFacts{}) = nil, want non-nil")
		}
		if got == in {
			t.Fatal("prepareFacts returned input pointer instead of a copy")
		}
		if got.Reachability != nil || got.Declared != nil || got.Identity != nil || got.Coordinator != nil || got.Trustlines != nil {
			t.Fatalf("prepareFacts(&AccountFacts{}) populated inner fields: %+v", got)
		}
	})

	t.Run("representative populated facts are copied and sanitized", func(t *testing.T) {
		t.Parallel()
		origHome := "issuer.\x1b[31mexample\u202e.org"
		origCoord := "coord.\u200bexample.org"
		origPass := "Public Global\x1b]0;title\x07 Network"
		origKey := "GA7Q\u202eKEY"
		origHorizon := "https://horizon.\u200bexample.org"
		origVersion := "2.0\x1b[0m"
		origAccount := "GA7Q\u200bACCT"
		in := &model.AccountFacts{
			Reachability: &model.Reachability{
				Low:    intPtr(1),
				Medium: intPtr(2),
				High:   nil,
			},
			Declared: &model.DeclaredFacts{
				Name:                "treasury\x1b[31m-main",
				Role:                model.Role("issuer\u200b"),
				ExpectedSigners:     intPtr(2),
				HomeDomain:          strPtr(origHome),
				Coordinator:         strPtr(origCoord),
				ExpectLocked:        boolPtr(true),
				ExpectLockedIgnored: false,
			},
			Identity: &model.IdentityFacts{
				HomeDomain:        "example.\u202eorg",
				Reachable:         true,
				Step:              "ok\x1b[1m",
				Detail:            "parsed\u200b",
				Status:            200,
				Hops:              1,
				Bytes:             128,
				CORSPresent:       true,
				NetworkPassphrase: strPtr(origPass),
				NetworkMatches:    boolPtr(true),
				SigningKey:        strPtr(origKey),
				HorizonURL:        strPtr(origHorizon),
				Version:           strPtr(origVersion),
				Accounts:          []string{origAccount},
				MalformedAccounts: 1,
			},
			Coordinator: &model.CoordinatorFact{
				DataKey: "multisig_\u200bcoord",
				Domain:  "coord.\x1b[31mexample.org",
				Valid:   true,
			},
			Trustlines: []model.TrustlineFact{
				{
					AssetCode:    "USD\u202eC",
					AssetIssuer:  "GA7Q\u200bISSUER",
					Authorized:   true,
					Clawback:     true,
					IssuerFlags:  &model.Flags{AuthRequired: true},
					IssuerStatus: "ok\x1b[0m",
				},
			},
		}

		got := prepareFacts(in)
		if got == nil {
			t.Fatal("prepareFacts returned nil for non-nil input")
		}

		// Reachability pointer and values survive untouched.
		if got.Reachability != in.Reachability || *got.Reachability.Low != 1 || *got.Reachability.Medium != 2 || got.Reachability.High != nil {
			t.Errorf("Reachability = %+v, want %+v", got.Reachability, in.Reachability)
		}

		// Declared fields are sanitized and copied without mutating the input.
		if got.Declared == nil || got.Declared == in.Declared {
			t.Fatalf("Declared was not copied: got=%p in=%p", got.Declared, in.Declared)
		}
		if got.Declared.Name != "treasury-main" {
			t.Errorf("Declared.Name = %q, want %q", got.Declared.Name, "treasury-main")
		}
		if got.Declared.Role != model.Role("issuer") {
			t.Errorf("Declared.Role = %q, want %q", got.Declared.Role, "issuer")
		}
		if got.Declared.HomeDomain == nil || *got.Declared.HomeDomain != "issuer.example.org" {
			t.Errorf("Declared.HomeDomain = %v, want issuer.example.org", got.Declared.HomeDomain)
		}
		if got.Declared.Coordinator == nil || *got.Declared.Coordinator != "coord.example.org" {
			t.Errorf("Declared.Coordinator = %v, want coord.example.org", got.Declared.Coordinator)
		}
		if *in.Declared.HomeDomain != origHome {
			t.Errorf("input Declared.HomeDomain was mutated to %q", *in.Declared.HomeDomain)
		}

		// Identity fields and slice are sanitized and copied independently.
		if got.Identity == nil || got.Identity == in.Identity {
			t.Fatalf("Identity was not copied: got=%p in=%p", got.Identity, in.Identity)
		}
		if got.Identity.HomeDomain != "example.org" || got.Identity.Step != "ok" || got.Identity.Detail != "parsed" {
			t.Errorf("Identity strings = (%q, %q, %q), want (example.org, ok, parsed)",
				got.Identity.HomeDomain, got.Identity.Step, got.Identity.Detail)
		}
		if *got.Identity.NetworkPassphrase != "Public Global Network" {
			t.Errorf("Identity.NetworkPassphrase = %q, want %q", *got.Identity.NetworkPassphrase, "Public Global Network")
		}
		if *got.Identity.SigningKey != "GA7QKEY" || *got.Identity.HorizonURL != "https://horizon.example.org" || *got.Identity.Version != "2.0" {
			t.Errorf("Identity pointers = (%q, %q, %q)", *got.Identity.SigningKey, *got.Identity.HorizonURL, *got.Identity.Version)
		}
		if !reflect.DeepEqual(got.Identity.Accounts, []string{"GA7QACCT"}) {
			t.Errorf("Identity.Accounts = %v, want [GA7QACCT]", got.Identity.Accounts)
		}
		if got.Identity.Status != 200 || got.Identity.Hops != 1 || got.Identity.Bytes != 128 || !got.Identity.CORSPresent || got.Identity.MalformedAccounts != 1 {
			t.Errorf("Identity numeric/bool fields were altered: %+v", got.Identity)
		}
		got.Identity.Accounts[0] = "MUTATED"
		if in.Identity.Accounts[0] != origAccount {
			t.Errorf("mutating output Identity.Accounts mutated input: %q", in.Identity.Accounts[0])
		}

		// Coordinator is sanitized and copied.
		if got.Coordinator == nil || got.Coordinator == in.Coordinator {
			t.Fatalf("Coordinator was not copied")
		}
		if got.Coordinator.DataKey != "multisig_coord" || got.Coordinator.Domain != "coord.example.org" || !got.Coordinator.Valid {
			t.Errorf("Coordinator = %+v, want sanitized values", got.Coordinator)
		}

		// Trustlines are sanitized and copied independently.
		if len(got.Trustlines) != 1 {
			t.Fatalf("Trustlines len = %d, want 1", len(got.Trustlines))
		}
		tl := got.Trustlines[0]
		if tl.AssetCode != "USDC" || tl.AssetIssuer != "GA7QISSUER" || tl.IssuerStatus != "ok" || !tl.Authorized || !tl.Clawback {
			t.Errorf("Trustlines[0] = %+v, want sanitized values", tl)
		}
		got.Trustlines[0].AssetCode = "MUTATED"
		if in.Trustlines[0].AssetCode != "USD\u202eC" {
			t.Errorf("mutating output Trustlines mutated input: %q", in.Trustlines[0].AssetCode)
		}
	})

	t.Run("nil optional string pointers inside declared and identity remain nil", func(t *testing.T) {
		t.Parallel()
		in := &model.AccountFacts{
			Declared: &model.DeclaredFacts{Name: "ops", Role: model.RoleOther},
			Identity: &model.IdentityFacts{HomeDomain: "example.org", Step: "ok"},
		}
		got := prepareFacts(in)
		if got.Declared.HomeDomain != nil || got.Declared.Coordinator != nil {
			t.Errorf("Declared nil pointers became non-nil: %+v", got.Declared)
		}
		if got.Identity.NetworkPassphrase != nil || got.Identity.SigningKey != nil || got.Identity.HorizonURL != nil || got.Identity.Version != nil {
			t.Errorf("Identity nil pointers became non-nil: %+v", got.Identity)
		}
		if got.Identity.Accounts == nil || len(got.Identity.Accounts) != 0 {
			t.Errorf("Identity.Accounts = %#v, want non-nil empty slice", got.Identity.Accounts)
		}
	})
}

func TestSanitizeDataBoundary(t *testing.T) {
	t.Parallel()

	t.Run("nil map returns nil", func(t *testing.T) {
		t.Parallel()
		if got := sanitizeData(nil); got != nil {
			t.Fatalf("sanitizeData(nil) = %#v, want nil", got)
		}
	})

	t.Run("empty map returns non-nil empty map", func(t *testing.T) {
		t.Parallel()
		in := map[string]string{}
		got := sanitizeData(in)
		if got == nil {
			t.Fatal("sanitizeData(empty) = nil, want non-nil empty map")
		}
		if len(got) != 0 {
			t.Fatalf("sanitizeData(empty) len = %d, want 0", len(got))
		}
	})

	t.Run("representative entries sanitize keys and values without mutating input", func(t *testing.T) {
		t.Parallel()
		in := map[string]string{
			"clean_key":             "clean_value",
			"bad\x1b[31m_key\u200b": "val\u202e\x1b]0;title\x07ue",
			"multi\nline\tkey":      "hello\r\nworld",
		}
		origSnapshot := map[string]string{
			"clean_key":             "clean_value",
			"bad\x1b[31m_key\u200b": "val\u202e\x1b]0;title\x07ue",
			"multi\nline\tkey":      "hello\r\nworld",
		}

		got := sanitizeData(in)
		want := map[string]string{
			"clean_key":      "clean_value",
			"bad_key":        "value",
			"multi line key": "hello world",
		}
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("sanitizeData() =\n%#v\nwant:\n%#v", got, want)
		}
		if !reflect.DeepEqual(in, origSnapshot) {
			t.Fatalf("sanitizeData mutated input map: got %#v", in)
		}

		// Mutating returned map must not affect input map.
		got["clean_key"] = "changed"
		if in["clean_key"] != "clean_value" {
			t.Fatalf("mutating output map changed input map: %q", in["clean_key"])
		}
	})
}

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
