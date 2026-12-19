package model

import (
	"errors"
	"testing"
)

func TestIdentityFactsValidateBoundary(t *testing.T) {
	t.Parallel()

	passphrase := "Public Global Stellar Network ; September 2015"
	matches := true
	misses := false

	tests := []struct {
		name    string
		facts   *IdentityFacts
		wantErr error
	}{
		{
			name:    "nil receiver",
			facts:   nil,
			wantErr: nil,
		},
		{
			name:    "zero value",
			facts:   &IdentityFacts{},
			wantErr: nil,
		},
		{
			name:    "verdict without passphrase",
			facts:   &IdentityFacts{NetworkMatches: &matches},
			wantErr: ErrIdentityNetworkPair,
		},
		{
			name:    "passphrase with false verdict",
			facts:   &IdentityFacts{NetworkPassphrase: &passphrase, NetworkMatches: &misses},
			wantErr: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if err := tt.facts.Validate(); !errors.Is(err, tt.wantErr) {
				t.Fatalf("Validate() = %v, want %v", err, tt.wantErr)
			}
		})
	}
}
