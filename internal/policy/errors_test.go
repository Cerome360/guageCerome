package policy

import (
	"errors"
	"testing"
)

func TestErrorStringBoundaries(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name string
		err  *Error
		want string
	}{
		{
			name: "zero value omits detail parentheses",
			err:  &Error{},
			want: "policy: ",
		},
		{
			name: "empty detail omits parentheses",
			err:  &Error{Kind: kindVersion, Message: "version must be 1"},
			want: "policy: version must be 1",
		},
		{
			name: "non-empty detail includes parenthesized detail",
			err:  &Error{Kind: kindNetwork, Message: "invalid network", Detail: "network"},
			want: "policy: invalid network (network)",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if got := tc.err.Error(); got != tc.want {
				t.Fatalf("Error() = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestErrorIsBoundaries(t *testing.T) {
	t.Parallel()

	base := ErrVersion

	cases := []struct {
		name   string
		err    *Error
		target error
		want   bool
	}{
		{
			name:   "nil target",
			err:    base,
			target: nil,
			want:   false,
		},
		{
			name:   "non-Error target",
			err:    base,
			target: errors.New("some other error"),
			want:   false,
		},
		{
			name:   "different ErrorKind",
			err:    base,
			target: ErrRole,
			want:   false,
		},
		{
			name:   "matching ErrorKind with different detail",
			err:    &Error{Kind: base.Kind, Message: "other", Detail: "version"},
			target: base,
			want:   true,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if got := tc.err.Is(tc.target); got != tc.want {
				t.Fatalf("Is(%v) = %v, want %v", tc.target, got, tc.want)
			}
		})
	}
}

func TestWithDetailBoundaries(t *testing.T) {
	t.Parallel()

	t.Run("empty detail boundary", func(t *testing.T) {
		t.Parallel()
		err := withDetail(ErrVersion, "")
		if err == nil {
			t.Fatal("withDetail returned nil, want non-nil error")
		}
		if !errors.Is(err, ErrVersion) {
			t.Fatalf("errors.Is(%v, ErrVersion) = false, want true", err)
		}
		if want := "policy: " + ErrVersion.Message; err.Error() != want {
			t.Fatalf("Error() = %q, want %q", err.Error(), want)
		}
	})

	t.Run("non-empty detail", func(t *testing.T) {
		t.Parallel()
		err := withDetail(ErrRole, "account[0].role")
		if err == nil {
			t.Fatal("withDetail returned nil, want non-nil error")
		}
		if !errors.Is(err, ErrRole) {
			t.Fatalf("errors.Is(%v, ErrRole) = false, want true", err)
		}
		if want := "policy: " + ErrRole.Message + " (account[0].role)"; err.Error() != want {
			t.Fatalf("Error() = %q, want %q", err.Error(), want)
		}
	})
}
