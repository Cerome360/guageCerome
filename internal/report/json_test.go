package report

import (
	"reflect"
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
