package policy

import (
	"bytes"
	"encoding/base32"
	"errors"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/posture-sec/guage/internal/model"
)

// These tests call the unexported validators directly, so a change to a
// boundary fails here rather than only through the loader's error paths.

func TestValidEndpointBoundaries(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name     string
		endpoint string
		want     bool
	}{
		{"https host", "https://horizon-testnet.stellar.org", true},
		{"https trailing slash", "https://horizon.stellar.org/", true},
		{"https port 1", "https://example.com:1", true},
		{"https port 65535", "https://example.com:65535", true},
		{"http localhost", "http://localhost:8000", true},
		{"http loopback v4", "http://127.0.0.1:8000", true},
		{"http loopback v6", "http://[::1]:8000", true},
		{"empty", "", false},
		{"port 0", "https://example.com:0", false},
		{"port 65536", "https://example.com:65536", false},
		{"empty port", "https://example.com:", false},
		{"http public host", "http://example.com", false},
		{"path", "https://example.com/horizon", false},
		{"query", "https://example.com/?a=1", false},
		{"fragment", "https://example.com/#x", false},
		{"userinfo", "https://user@example.com", false},
		{"no host", "https://", false},
		{"other scheme", "ftp://example.com", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := validEndpoint(tt.endpoint); got != tt.want {
				t.Fatalf("validEndpoint(%q) = %v, want %v", tt.endpoint, got, tt.want)
			}
		})
	}
}

func TestAccountValidateBoundaries(t *testing.T) {
	t.Parallel()
	intp := func(v int) *int { return &v }
	strp := func(v string) *string { return &v }
	tests := []struct {
		name    string
		account Account
		want    error
		detail  string
	}{
		{"minimal account", Account{ID: accountOne}, nil, ""},
		{"thresholds at 0 and 255", Account{ID: accountOne, ExpectedThresholds: &ExpectedThresholds{Low: intp(0), High: intp(255)}}, nil, ""},
		{"signer weight 255", Account{ID: accountOne, ExpectedSigners: &[]ExpectedSigner{{Key: accountTwo, Weight: 255}}}, nil, ""},
		{"empty id", Account{}, ErrNotAccount, "account[3].id"},
		{"unknown role", Account{ID: accountOne, Role: "Issuer"}, ErrRole, "account[3].role"},
		{"signer weight 256", Account{ID: accountOne, ExpectedSigners: &[]ExpectedSigner{{Key: accountTwo, Weight: 256}}}, ErrWeight, "account[3].expected_signers[0].weight"},
		{"signer weight -1", Account{ID: accountOne, ExpectedSigners: &[]ExpectedSigner{{Key: accountTwo, Weight: -1}}}, ErrWeight, "account[3].expected_signers[0].weight"},
		{"duplicate signer", Account{ID: accountOne, ExpectedSigners: &[]ExpectedSigner{{Key: accountTwo, Weight: 1}, {Key: accountTwo, Weight: 2}}}, ErrDuplicateSigner, "account[3].expected_signers[1].key"},
		{"threshold 256", Account{ID: accountOne, ExpectedThresholds: &ExpectedThresholds{Medium: intp(256)}}, ErrThreshold, "account[3].expected_thresholds.medium"},
		{"threshold -1", Account{ID: accountOne, ExpectedThresholds: &ExpectedThresholds{Low: intp(-1)}}, ErrThreshold, "account[3].expected_thresholds.low"},
		{"empty home domain", Account{ID: accountOne, HomeDomain: strp("")}, ErrHomeDomain, "account[3].home_domain"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			a := tt.account
			err := a.validate(3)
			if tt.want == nil {
				if err != nil {
					t.Fatalf("validate() = %v, want nil", err)
				}
				return
			}
			if !errors.Is(err, tt.want) {
				t.Fatalf("validate() = %v, want %v", err, tt.want)
			}
			if !strings.Contains(err.Error(), tt.detail) {
				t.Fatalf("validate() = %q, want detail %q", err, tt.detail)
			}
		})
	}
}

func TestAccountValidateDefaultsRole(t *testing.T) {
	t.Parallel()
	a := Account{ID: accountOne}
	if err := a.validate(0); err != nil {
		t.Fatalf("validate() = %v, want nil", err)
	}
	if a.Role != model.RoleOther {
		t.Fatalf("Role = %q, want %q", a.Role, model.RoleOther)
	}
}

func TestValidRoleBoundaries(t *testing.T) {
	t.Parallel()
	for _, role := range []model.Role{model.RoleIssuer, model.RoleTreasury, model.RoleDistribution, model.RoleMerchant, model.RoleOther} {
		if !validRole(role) {
			t.Errorf("validRole(%q) = false, want true", role)
		}
	}
	for _, role := range []model.Role{"", " ", "Issuer", "ISSUER", model.RoleIssuer + " ", "issuers", "admin"} {
		if validRole(role) {
			t.Errorf("validRole(%q) = true, want false", role)
		}
	}
}

func TestValidHomeDomainBoundaries(t *testing.T) {
	t.Parallel()
	label63 := strings.Repeat("a", 63)
	// Three 63-byte labels, a 59-byte label, a 1-byte label and four dots is
	// exactly 253 bytes.
	max253 := strings.Join([]string{label63, label63, label63, label63[:59], "a"}, ".")
	if len(max253) != 253 {
		t.Fatalf("fixture length = %d, want 253", len(max253))
	}
	tests := []struct {
		name   string
		domain string
		want   bool
	}{
		{"two labels", "example.com", true},
		{"63 byte label", label63 + ".com", true},
		{"253 bytes", max253, true},
		{"inner hyphen", "a-b.example.com", true},
		{"empty", "", false},
		{"254 bytes", "a" + max253, false},
		{"64 byte label", label63 + "a.com", false},
		{"single label", "localhost", false},
		{"trailing dot", "example.com.", false},
		{"empty label", "a..com", false},
		{"leading hyphen", "-a.com", false},
		{"trailing hyphen", "a-.com", false},
		{"ipv4", "127.0.0.1", false},
		{"port", "example.com:443", false},
		{"path", "example.com/x", false},
		{"space", "exa mple.com", false},
		{"non ascii", "exämple.com", false},
		{"underscore", "ex_ample.com", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := validHomeDomain(tt.domain); got != tt.want {
				t.Fatalf("validHomeDomain(%q) = %v, want %v", tt.domain, got, tt.want)
			}
		})
	}
}

// testStrkey builds a valid canonical strkey with the given 5-bit version and
// payload at test time so no seed-shaped literal is ever committed.
func testStrkey(version byte, body []byte) string {
	raw := make([]byte, 0, 1+len(body)+2)
	raw = append(raw, version<<3)
	raw = append(raw, body...)
	sum := crc16(raw)
	raw = append(raw, byte(sum), byte(sum>>8))
	return base32.StdEncoding.WithPadding(base32.NoPadding).EncodeToString(raw)
}

func TestValidSignerKey(t *testing.T) {
	t.Parallel()

	key32 := bytes.Repeat([]byte{0x42}, 32)
	mux40 := append(append([]byte{}, key32...), bytes.Repeat([]byte{0x11}, 8)...)
	balance33 := append([]byte{0}, key32...)
	signedPayload := append(append([]byte{}, key32...), 0, 0, 0, 32)
	signedPayload = append(signedPayload, bytes.Repeat([]byte{0x5A}, 32)...)

	tests := []struct {
		name string
		key  string
		want bool
	}{
		// Representative valid signer key kinds.
		{"account ID G vector", accountOne, true},
		{"account ID G encoded", testStrkey(6, key32), true},
		{"pre-auth tx T", testStrkey(19, key32), true},
		{"hash(x) X", testStrkey(23, key32), true},
		{"signed payload P", testStrkey(15, signedPayload), true},

		// Boundary and disallowed inputs.
		{"empty string", "", false},
		{"whitespace only", "   ", false},
		{"leading space around G", " " + accountOne, false},
		{"trailing space around G", accountOne + " ", false},
		{"lowercase G key", strings.ToLower(accountOne), false},
		{"bad checksum G key", accountOne[:len(accountOne)-1] + "A", false},
		{"truncated G key", accountOne[:len(accountOne)-1], false},
		{"not a strkey", "not-an-address", false},
		{"secret seed S", testSeed(), false},
		{"muxed account M", testStrkey(12, mux40), false},
		{"contract C", testStrkey(2, key32), false},
		{"claimable balance B", testStrkey(1, balance33), false},
		{"liquidity pool L", testStrkey(11, key32), false},
		{"muxed contract version 22", testStrkey(22, mux40), false},
		{"unknown version 0", testStrkey(0, key32), false},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := validSignerKey(tt.key); got != tt.want {
				t.Fatalf("validSignerKey(%q) = %v, want %v", tt.key, got, tt.want)
			}
		})
	}
}

func TestValidHostRune(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		r    rune
		want bool
	}{
		// Lowercase boundaries.
		{"below a (backtick)", '`', false},
		{"lower bound a", 'a', true},
		{"interior lowercase m", 'm', true},
		{"upper bound z", 'z', true},
		{"above z (left brace)", '{', false},

		// Uppercase boundaries.
		{"below A (at sign)", '@', false},
		{"lower bound A", 'A', true},
		{"interior uppercase M", 'M', true},
		{"upper bound Z", 'Z', true},
		{"above Z (left bracket)", '[', false},

		// Digit boundaries.
		{"below 0 (slash)", '/', false},
		{"lower bound 0", '0', true},
		{"interior digit 5", '5', true},
		{"upper bound 9", '9', true},
		{"above 9 (colon)", ':', false},

		// Allowed punctuation and immediate neighbours.
		{"below hyphen (comma)", ',', false},
		{"hyphen", '-', true},
		{"dot", '.', true},

		// Disallowed ASCII and non-ASCII boundaries.
		{"NUL", 0x00, false},
		{"space", ' ', false},
		{"underscore", '_', false},
		{"asterisk", '*', false},
		{"DEL", 0x7f, false},
		{"first non-ASCII", 0x80, false},
		{"accented letter", 'é', false},
		{"negative rune", -1, false},
		{"replacement rune", utf8.RuneError, false},
		{"max unicode scalar", utf8.MaxRune, false},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := validHostRune(tt.r); got != tt.want {
				t.Fatalf("validHostRune(%q / U+%04X) = %v, want %v", tt.r, tt.r, got, tt.want)
			}
		})
	}

	t.Run("full ASCII sweep", func(t *testing.T) {
		t.Parallel()
		const allowed = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789-."
		for r := rune(0); r <= 0x7f; r++ {
			want := strings.ContainsRune(allowed, r)
			if got := validHostRune(r); got != want {
				t.Fatalf("validHostRune(0x%02x) = %v, want %v", r, got, want)
			}
		}
	})
}

func TestAcceptanceValidate(t *testing.T) {
	t.Parallel()

	datePtr := func(s string) *Date {
		d := Date(s)
		return &d
	}

	key32 := bytes.Repeat([]byte{0x42}, 32)
	mux40 := append(append([]byte{}, key32...), bytes.Repeat([]byte{0x11}, 8)...)
	seed := testSeed()

	validBase := func() Acceptance {
		return Acceptance{
			Rule:    "flag-drift",
			Account: accountOne,
			Reason:  "Regulated asset; clawback disclosed in terms",
		}
	}

	t.Run("valid inputs", func(t *testing.T) {
		t.Parallel()
		tests := []struct {
			name  string
			index int
			acc   Acceptance
		}{
			{
				name:  "minimal valid acceptance",
				index: 0,
				acc:   validBase(),
			},
			{
				name:  "testnet with valid expiry",
				index: 2,
				acc: Acceptance{
					Rule:    "flag-undeclared-clawback",
					Account: accountTwo,
					Network: "testnet",
					Reason:  "reviewed",
					Expires: datePtr("2027-04-27"),
				},
			},
			{
				name:  "mainnet with leap day expiry",
				index: 1,
				acc: Acceptance{
					Rule:    "sig-hashx",
					Account: accountOne,
					Network: "mainnet",
					Reason:  "escrow hash lock",
					Expires: datePtr("2028-02-29"),
				},
			},
			{
				name:  "custom network passphrase",
				index: 0,
				acc: Acceptance{
					Rule:    "id-toml-unreachable",
					Account: accountOne,
					Network: "Standalone Network ; January 2026",
					Reason:  "offline lab",
				},
			},
		}

		for _, tt := range tests {
			tt := tt
			t.Run(tt.name, func(t *testing.T) {
				t.Parallel()
				acc := tt.acc
				if err := acc.validate(tt.index); err != nil {
					t.Fatalf("validate(%d) = %v, want nil", tt.index, err)
				}
			})
		}
	})

	t.Run("invalid boundary inputs", func(t *testing.T) {
		t.Parallel()
		tests := []struct {
			name       string
			index      int
			mutate     func(*Acceptance)
			wantErr    error
			wantDetail string
		}{
			// Rule boundaries.
			{"empty rule", 0, func(a *Acceptance) { a.Rule = "" }, ErrAcceptRule, "accept[0].rule"},
			{"wildcard rule", 1, func(a *Acceptance) { a.Rule = "*" }, ErrAcceptRule, "accept[1].rule"},
			{"glob rule", 0, func(a *Acceptance) { a.Rule = "flag-*" }, ErrAcceptRule, "accept[0].rule"},
			{"rule without hyphen", 0, func(a *Acceptance) { a.Rule = "flagdrift" }, ErrAcceptRule, "accept[0].rule"},
			{"rule leading hyphen", 0, func(a *Acceptance) { a.Rule = "-flag-drift" }, ErrAcceptRule, "accept[0].rule"},
			{"rule trailing hyphen", 0, func(a *Acceptance) { a.Rule = "flag-drift-" }, ErrAcceptRule, "accept[0].rule"},
			{"rule uppercase", 0, func(a *Acceptance) { a.Rule = "Flag-drift" }, ErrAcceptRule, "accept[0].rule"},
			{"non-acceptable acct-missing", 3, func(a *Acceptance) { a.Rule = "acct-missing" }, ErrAcceptRule, "accept[3].rule"},
			{"non-acceptable acct-network-mismatch", 0, func(a *Acceptance) { a.Rule = "acct-network-mismatch" }, ErrAcceptRule, "accept[0].rule"},
			{"non-acceptable sig-threshold-unreachable", 0, func(a *Acceptance) { a.Rule = "sig-threshold-unreachable" }, ErrAcceptRule, "accept[0].rule"},
			{"non-acceptable src-disagreement", 0, func(a *Acceptance) { a.Rule = "src-disagreement" }, ErrAcceptRule, "accept[0].rule"},

			// Account boundaries.
			{"empty account", 0, func(a *Acceptance) { a.Account = "" }, ErrAccept, "accept[0].account"},
			{"wildcard account", 2, func(a *Acceptance) { a.Account = "*" }, ErrAccept, "accept[2].account"},
			{"bad checksum account", 0, func(a *Acceptance) { a.Account = accountOne[:len(accountOne)-1] + "A" }, ErrAccept, "accept[0].account"},
			{"muxed account", 0, func(a *Acceptance) { a.Account = testStrkey(12, mux40) }, ErrAccept, "accept[0].account"},
			{"contract account", 0, func(a *Acceptance) { a.Account = testStrkey(2, key32) }, ErrAccept, "accept[0].account"},
			{"pre-auth tx signer key as account", 0, func(a *Acceptance) { a.Account = testStrkey(19, key32) }, ErrAccept, "accept[0].account"},
			{"hashx signer key as account", 0, func(a *Acceptance) { a.Account = testStrkey(23, key32) }, ErrAccept, "accept[0].account"},
			{"secret seed as account", 0, func(a *Acceptance) { a.Account = seed }, ErrAccept, "accept[0].account"},

			// Network boundaries.
			{"unknown network name", 0, func(a *Acceptance) { a.Network = "futurenet" }, ErrNetwork, "accept[0].network"},
			{"whitespace-only network", 1, func(a *Acceptance) { a.Network = "   " }, ErrNetwork, "accept[1].network"},
			{"network missing semicolon separator", 0, func(a *Acceptance) { a.Network = "Custom Network 2026" }, ErrNetwork, "accept[0].network"},
			{"network with leading space", 0, func(a *Acceptance) { a.Network = " testnet" }, ErrNetwork, "accept[0].network"},
			{"network with control char", 0, func(a *Acceptance) { a.Network = "Custom\x01 ; 2026" }, ErrNetwork, "accept[0].network"},
			{"network over 200 bytes", 0, func(a *Acceptance) { a.Network = strings.Repeat("a", 198) + " ; x" }, ErrNetwork, "accept[0].network"},

			// Reason boundaries.
			{"empty reason", 0, func(a *Acceptance) { a.Reason = "" }, ErrAccept, "accept[0].reason"},
			{"whitespace-only reason", 4, func(a *Acceptance) { a.Reason = " \t\r\n " }, ErrAccept, "accept[4].reason"},

			// Expires boundaries.
			{"empty date pointer", 0, func(a *Acceptance) { a.Expires = datePtr("") }, ErrAccept, "accept[0].expires"},
			{"invalid month in expiry", 5, func(a *Acceptance) { a.Expires = datePtr("2027-13-01") }, ErrAccept, "accept[5].expires"},
			{"non-leap feb 29 expiry", 0, func(a *Acceptance) { a.Expires = datePtr("2027-02-29") }, ErrAccept, "accept[0].expires"},
			{"slash-formatted expiry", 0, func(a *Acceptance) { a.Expires = datePtr("2027/04/27") }, ErrAccept, "accept[0].expires"},
		}

		for _, tt := range tests {
			tt := tt
			t.Run(tt.name, func(t *testing.T) {
				t.Parallel()
				acc := validBase()
				tt.mutate(&acc)
				err := acc.validate(tt.index)
				if !errors.Is(err, tt.wantErr) {
					t.Fatalf("validate(%d) error = %v, want %v", tt.index, err, tt.wantErr)
				}
				var pe *Error
				if !errors.As(err, &pe) {
					t.Fatalf("validate(%d) error type = %T, want *Error", tt.index, err)
				}
				if pe.Detail != tt.wantDetail {
					t.Fatalf("validate(%d) detail = %q, want %q", tt.index, pe.Detail, tt.wantDetail)
				}
				if strings.Contains(err.Error(), seed) {
					t.Fatal("validate error echoed secret seed")
				}
			})
		}
	})
}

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
