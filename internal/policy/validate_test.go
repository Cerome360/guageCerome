package policy

import (
	"bytes"
	"encoding/base32"
	"errors"
	"strings"
	"testing"
	"unicode/utf8"
)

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
