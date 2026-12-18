package policy

import (
	"errors"
	"strings"
	"testing"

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
