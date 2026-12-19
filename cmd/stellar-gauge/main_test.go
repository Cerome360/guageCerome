package main

import (
	"bytes"
	"errors"
	"os"
	"os/exec"
	"strings"
	"testing"

	"github.com/posture-sec/guage/internal/model"
)

func TestRunCLIBoundary(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := runCLI(nil, &stdout, &stderr, deps{})
	if code != int(model.ExitUsage) {
		t.Fatalf("runCLI(nil) = %d, want %d", code, model.ExitUsage)
	}
	if stdout.Len() != 0 {
		t.Fatalf("runCLI(nil) wrote stdout %q, want empty", stdout.String())
	}
	if !strings.Contains(stderr.String(), "usage: stellar-gauge") {
		t.Fatalf("runCLI(nil) stderr = %q, want usage text", stderr.String())
	}
}

func TestRunCLIRepresentative(t *testing.T) {
	cases := []struct {
		name       string
		args       []string
		wantCode   int
		wantStdout string
		wantStderr string
	}{
		{
			name:       "version",
			args:       []string{"version"},
			wantCode:   int(model.ExitPass),
			wantStdout: "stellar-gauge " + version + "\n",
		},
		{
			name:       "help",
			args:       []string{"help"},
			wantCode:   int(model.ExitPass),
			wantStdout: usageText,
		},
		{
			name:       "unknown command",
			args:       []string{"bogus"},
			wantCode:   int(model.ExitUsage),
			wantStderr: "stellar-gauge: unknown command \"bogus\"\n",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			code := runCLI(tc.args, &stdout, &stderr, deps{})
			if code != tc.wantCode {
				t.Fatalf("runCLI(%v) = %d, want %d", tc.args, code, tc.wantCode)
			}
			if tc.wantStdout != "" && stdout.String() != tc.wantStdout {
				t.Fatalf("runCLI(%v) stdout = %q, want %q", tc.args, stdout.String(), tc.wantStdout)
			}
			if tc.wantStdout == "" && stdout.Len() != 0 {
				t.Fatalf("runCLI(%v) stdout = %q, want empty", tc.args, stdout.String())
			}
			if tc.wantStderr != "" && !strings.Contains(stderr.String(), tc.wantStderr) {
				t.Fatalf("runCLI(%v) stderr = %q, want it to contain %q", tc.args, stderr.String(), tc.wantStderr)
			}
			if tc.wantStderr == "" && stderr.Len() != 0 {
				t.Fatalf("runCLI(%v) stderr = %q, want empty", tc.args, stderr.String())
			}
		})
	}
}

const usageText = `usage: stellar-gauge <command> [options]

commands:
  check     audit accounts named on the command line, with no policy file
  audit     audit the accounts declared in a policy file
  snapshot  record current account state to a baseline file
  diff      compare current account state against a saved baseline
  version   print the version

run "stellar-gauge check -h", "stellar-gauge audit -h", "stellar-gauge snapshot -h" or "stellar-gauge diff -h" for the options.
`

type failWriteWriter struct{}

func (failWriteWriter) Write([]byte) (int, error) {
	return 0, errors.New("write failed")
}

func TestUsageBoundary(t *testing.T) {
	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("usage with a failing writer panicked: %v", r)
		}
	}()
	usage(failWriteWriter{})
}

func TestUsageRepresentative(t *testing.T) {
	var buf bytes.Buffer
	usage(&buf)
	if buf.String() != usageText {
		t.Fatalf("usage() = %q, want %q", buf.String(), usageText)
	}
}

func TestMainBoundaryAndRepresentative(t *testing.T) {
	if os.Getenv("GAUGE_TEST_MAIN_HELPER") == "1" {
		os.Args = []string{"stellar-gauge"}
		if arg := os.Getenv("GAUGE_TEST_MAIN_ARG"); arg != "" {
			os.Args = append(os.Args, arg)
		}
		main()
		return
	}

	exe, err := os.Executable()
	if err != nil {
		t.Fatalf("locating test binary: %v", err)
	}
	cases := []struct {
		name       string
		arg        string
		wantCode   int
		wantStdout string
		wantStderr string
	}{
		{name: "boundary/no arguments", arg: "", wantCode: int(model.ExitUsage), wantStderr: "usage: stellar-gauge"},
		{name: "representative/version", arg: "version", wantCode: int(model.ExitPass), wantStdout: "stellar-gauge " + version + "\n"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			cmd := exec.Command(exe, "-test.run=^TestMainBoundaryAndRepresentative$")
			cmd.Env = append(os.Environ(), "GAUGE_TEST_MAIN_HELPER=1", "GAUGE_TEST_MAIN_ARG="+tc.arg)
			var stdout, stderr bytes.Buffer
			cmd.Stdout = &stdout
			cmd.Stderr = &stderr
			err := cmd.Run()
			code := 0
			if exc, ok := err.(*exec.ExitError); ok {
				code = exc.ExitCode()
			} else if err != nil {
				t.Fatalf("running main helper: %v", err)
			}
			if code != tc.wantCode {
				t.Fatalf("main exit = %d, want %d (stdout %q, stderr %q)", code, tc.wantCode, stdout.String(), stderr.String())
			}
			if strings.Contains(stdout.String()+stderr.String(), "panic:") {
				t.Fatalf("main panicked: stdout %q, stderr %q", stdout.String(), stderr.String())
			}
			if tc.wantStdout != "" && stdout.String() != tc.wantStdout {
				t.Fatalf("main stdout = %q, want %q", stdout.String(), tc.wantStdout)
			}
			if tc.wantStdout == "" && stdout.Len() != 0 {
				t.Fatalf("main stdout = %q, want empty", stdout.String())
			}
			if tc.wantStderr != "" && !strings.Contains(stderr.String(), tc.wantStderr) {
				t.Fatalf("main stderr = %q, want it to contain %q", stderr.String(), tc.wantStderr)
			}
		})
	}
}
