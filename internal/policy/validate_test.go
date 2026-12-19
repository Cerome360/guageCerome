package policy

import (
	"errors"
	"strings"
	"testing"

	"github.com/posture-sec/guage/internal/model"
)

func TestConfigValidate(t *testing.T) {
	t.Parallel()

	t.Run("boundary rejections", func(t *testing.T) {
		t.Parallel()
		tests := []struct {
			name       string
			cfg        Config
			wantErr    error
			wantDetail string
		}{
			{
				name:    "zero value config fails version check",
				cfg:     Config{},
				wantErr: ErrVersion,
			},
			{
				name:    "unsupported version 2",
				cfg:     Config{Version: 2, Network: "testnet", Accounts: []Account{{ID: accountOne}}},
				wantErr: ErrVersion,
			},
			{
				name:    "empty network",
				cfg:     Config{Version: 1, Network: "", Accounts: []Account{{ID: accountOne}}},
				wantErr: ErrNetwork,
			},
			{
				name:    "unrecognized network name",
				cfg:     Config{Version: 1, Network: "futurenet", Accounts: []Account{{ID: accountOne}}},
				wantErr: ErrNetwork,
			},
			{
				name: "plain http non-loopback endpoint",
				cfg: Config{
					Version:   1,
					Network:   "testnet",
					Endpoints: []string{"http://horizon.stellar.org"},
					Accounts:  []Account{{ID: accountOne}},
				},
				wantErr:    ErrEndpoint,
				wantDetail: "endpoints[0]",
			},
			{
				name: "second endpoint invalid",
				cfg: Config{
					Version:   1,
					Network:   "testnet",
					Endpoints: []string{"https://horizon-testnet.stellar.org", "ftp://horizon.stellar.org"},
					Accounts:  []Account{{ID: accountOne}},
				},
				wantErr:    ErrEndpoint,
				wantDetail: "endpoints[1]",
			},
			{
				name:       "nil accounts slice",
				cfg:        Config{Version: 1, Network: "testnet"},
				wantErr:    ErrNoAccounts,
				wantDetail: "account",
			},
			{
				name:       "empty accounts slice",
				cfg:        Config{Version: 1, Network: "testnet", Accounts: []Account{}},
				wantErr:    ErrNoAccounts,
				wantDetail: "account",
			},
			{
				name:       "invalid account ID",
				cfg:        Config{Version: 1, Network: "testnet", Accounts: []Account{{ID: "not-a-strkey"}}},
				wantErr:    ErrNotAccount,
				wantDetail: "account[0].id",
			},
			{
				name: "duplicate account ID",
				cfg: Config{
					Version:  1,
					Network:  "testnet",
					Accounts: []Account{{ID: accountOne}, {ID: accountOne}},
				},
				wantErr:    ErrDuplicateAccount,
				wantDetail: "account[1].id",
			},
			{
				name: "non-acceptable rule in accept",
				cfg: Config{
					Version:  1,
					Network:  "testnet",
					Accounts: []Account{{ID: accountOne}},
					Accepts: []Acceptance{
						{Rule: "acct-missing", Account: accountOne, Reason: "cannot accept"},
					},
				},
				wantErr:    ErrAcceptRule,
				wantDetail: "accept[0].rule",
			},
			{
				name: "duplicate accept triple",
				cfg: Config{
					Version:  1,
					Network:  "testnet",
					Accounts: []Account{{ID: accountOne}},
					Accepts: []Acceptance{
						{Rule: "flag-drift", Account: accountOne, Network: "testnet", Reason: "first"},
						{Rule: "flag-drift", Account: accountOne, Network: "testnet", Reason: "second"},
					},
				},
				wantErr:    ErrDuplicateAccept,
				wantDetail: "accept[1]",
			},
		}

		for _, tt := range tests {
			tt := tt
			t.Run(tt.name, func(t *testing.T) {
				t.Parallel()
				cfg := tt.cfg
				err := cfg.validate()
				if err == nil {
					t.Fatalf("validate() = nil, want %v", tt.wantErr)
				}
				if !errors.Is(err, tt.wantErr) {
					t.Fatalf("validate() = %v, want %v", err, tt.wantErr)
				}
				var policyErr *Error
				if !errors.As(err, &policyErr) {
					t.Fatalf("validate() error %T is not *policy.Error", err)
				}
				if policyErr.Detail != tt.wantDetail {
					t.Fatalf("validate() detail = %q, want %q", policyErr.Detail, tt.wantDetail)
				}
			})
		}
	})

	t.Run("minimal valid config defaults omitted role", func(t *testing.T) {
		t.Parallel()
		cfg := Config{
			Version:  1,
			Network:  "testnet",
			Accounts: []Account{{ID: accountOne}},
		}
		if err := cfg.validate(); err != nil {
			t.Fatalf("validate() = %v, want nil", err)
		}
		if cfg.Accounts[0].Role != model.RoleOther {
			t.Fatalf("Accounts[0].Role = %q, want %q", cfg.Accounts[0].Role, model.RoleOther)
		}
	})

	t.Run("representative valid config with distinct network accepts", func(t *testing.T) {
		t.Parallel()
		cfg := Config{
			Version:   1,
			Network:   "mainnet",
			Endpoints: []string{"https://horizon.stellar.org", "http://127.0.0.1:8000"},
			Accounts: []Account{
				{ID: accountOne, Role: model.RoleTreasury},
				{ID: accountTwo, Role: model.RoleIssuer},
			},
			Accepts: []Acceptance{
				{Rule: "flag-drift", Account: accountOne, Network: "mainnet", Reason: "planned migration"},
				{Rule: "flag-drift", Account: accountOne, Network: "testnet", Reason: "staging mirror"},
			},
		}
		if err := cfg.validate(); err != nil {
			t.Fatalf("validate() = %v, want nil", err)
		}
	})
}
func TestValidNetwork(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name    string
		network string
		want    bool
	}{
		{name: "empty string", network: "", want: false},
		{name: "whitespace only", network: " ", want: false},
		{name: "leading whitespace", network: " mainnet", want: false},
		{name: "trailing whitespace", network: "testnet ", want: false},
		{name: "uppercase mainnet", network: "MAINNET", want: false},
		{name: "mixed case testnet", network: "Testnet", want: false},
		{name: "bare unknown name", network: "futurenet", want: false},
		{name: "semicolon without spaces", network: "Custom;2026", want: false},
		{name: "semicolon missing trailing space", network: "Custom ;2026", want: false},
		{name: "semicolon missing leading space", network: "Custom; 2026", want: false},
		{name: "201 bytes exceeds cap", network: strings.Repeat("a", 197) + " ; b", want: false},
		{name: "nul control byte", network: "Custom \x00 ; 2026", want: false},
		{name: "newline control byte", network: "Custom \n ; 2026", want: false},
		{name: "0x1f control byte", network: "Custom \x1f ; 2026", want: false},
		{name: "0x7f del byte", network: "Custom \x7f ; 2026", want: false},
		{name: "named mainnet", network: "mainnet", want: true},
		{name: "named testnet", network: "testnet", want: true},
		{name: "public passphrase", network: "Public Global Stellar Network ; September 2015", want: true},
		{name: "test passphrase", network: "Test SDF Network ; September 2015", want: true},
		{name: "short custom passphrase", network: "a ; b", want: true},
		{name: "exact 200 byte passphrase", network: strings.Repeat("a", 196) + " ; b", want: true},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := validNetwork(tt.network); got != tt.want {
				t.Fatalf("validNetwork(%q) = %v, want %v", tt.network, got, tt.want)
			}
		})
	}
}
func TestLoopbackHost(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		host string
		want bool
	}{
		{name: "empty host", host: "", want: false},
		{name: "whitespace only", host: " ", want: false},
		{name: "leading whitespace", host: " localhost", want: false},
		{name: "trailing whitespace", host: "localhost ", want: false},
		{name: "localhost with trailing dot", host: "localhost.", want: false},
		{name: "subdomain of localhost", host: "sub.localhost", want: false},
		{name: "ipv4 unspecified", host: "0.0.0.0", want: false},
		{name: "ipv6 unspecified", host: "::", want: false},
		{name: "just below 127/8", host: "126.255.255.255", want: false},
		{name: "just above 127/8", host: "128.0.0.1", want: false},
		{name: "ipv6 adjacent to loopback", host: "::2", want: false},
		{name: "bracketed ipv6 loopback", host: "[::1]", want: false},
		{name: "rfc1918 10/8", host: "10.0.0.1", want: false},
		{name: "rfc1918 192.168/16", host: "192.168.1.1", want: false},
		{name: "public hostname", host: "example.com", want: false},
		{name: "localhost lowercase", host: "localhost", want: true},
		{name: "localhost uppercase", host: "LOCALHOST", want: true},
		{name: "localhost mixed case", host: "LocalHost", want: true},
		{name: "ipv4 standard loopback", host: "127.0.0.1", want: true},
		{name: "ipv4 loopback range start", host: "127.0.0.0", want: true},
		{name: "ipv4 loopback range end", host: "127.255.255.255", want: true},
		{name: "ipv6 loopback short", host: "::1", want: true},
		{name: "ipv6 loopback expanded", host: "0:0:0:0:0:0:0:1", want: true},
		{name: "ipv4-mapped ipv6 loopback", host: "::ffff:127.0.0.1", want: true},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := loopbackHost(tt.host); got != tt.want {
				t.Fatalf("loopbackHost(%q) = %v, want %v", tt.host, got, tt.want)
			}
		})
	}
}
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
