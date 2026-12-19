package policy

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/BurntSushi/toml"
)

func TestLoadFileBoundaries(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "policy.toml")
	cfg, err := LoadFile(path)
	var rejection *Error
	if cfg != nil || !errors.Is(err, ErrRead) || !errors.As(err, &rejection) || rejection.Detail != "open" {
		t.Fatalf("missing file: got config %v, error %v", cfg != nil, err)
	}
	if err := os.WriteFile(path, []byte(validPolicy()), 0600); err != nil {
		t.Fatal(err)
	}
	cfg, err = LoadFile(path)
	if err != nil || cfg == nil || cfg.Network != "testnet" || len(cfg.Accounts) != 1 {
		t.Fatalf("expected one testnet account, error %v", err)
	}
	if err := os.WriteFile(path, []byte("version = ["), 0600); err != nil {
		t.Fatal(err)
	}
	if cfg, err := LoadFile(path); cfg != nil || !errors.Is(err, ErrSyntax) {
		t.Fatalf("malformed file: got config %v, error %v", cfg != nil, err)
	}
}

func TestParseDetailBoundaries(t *testing.T) {
	t.Parallel()
	var parse toml.ParseError
	parse.Position.Line, parse.Position.Col = 3, 7
	keyed := parse
	keyed.LastKey = "a\"b"
	var missing *toml.ParseError
	for _, tc := range []struct {
		name string
		err  error
		want string
	}{
		{"nil", nil, ""},
		{"other", errors.New("unrelated"), ""},
		{"nil pointer", missing, ""},
		{"wrapped value", fmt.Errorf("decode: %w", parse), "line 3, column 7"},
		{"pointer", &keyed, "line 3, column 7, last key \"a\\\"b\""},
	} {
		if got := parseDetail(tc.err); got != tc.want {
			t.Errorf("%s: got %q, want %q", tc.name, got, tc.want)
		}
	}
}

func TestContainsSeedBoundaries(t *testing.T) {
	t.Parallel()
	tail := strings.Repeat("a", 55)
	for _, tc := range []struct {
		name, input string
		want        bool
	}{
		{"empty", "", false},
		{"short", "S" + tail[:54], false},
		{"exact", "S" + tail, true},
		{"long", "S" + tail + "2", false},
		{"embedded", "2S" + tail, false},
		{"other prefix", "G" + tail, false},
		{"lowercase in comment", "# note: s" + tail + "!", true},
		{"invalid digit", "S" + tail[:54] + "8", false},
	} {
		if got := containsSeed([]byte(tc.input)); got != tc.want {
			t.Errorf("%s: got %t, want %t", tc.name, got, tc.want)
		}
	}
}

func TestBase32ByteAlphabet(t *testing.T) {
	t.Parallel()
	const alphabet = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz234567"
	for i := 0; i < 256; i++ {
		b := byte(i)
		if got, want := base32Byte(b), strings.IndexByte(alphabet, b) >= 0; got != want {
			t.Errorf("byte %#02x: got %t, want %t", b, got, want)
		}
	}
}
