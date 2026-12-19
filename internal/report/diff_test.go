package report_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/posture-sec/guage/internal/model"
	"github.com/posture-sec/guage/internal/report"
)

func sampleDiffReport(hasDiff bool) model.DiffReport {
	d := model.DiffReport{
		Banner:         model.BaselineBanner,
		ToolVersion:    "v0.1.0",
		Network:        "Test SDF Network ; September 2015",
		BaselineLedger: 1000,
		CurrentLedger:  1050,
		HasDiff:        hasDiff,
		ExitCode:       model.ExitPass,
	}
	if hasDiff {
		d.ExitCode = model.ExitFindings
		d.Accounts = []model.AccountDiff{
			{
				AccountID: "GA7QYNF7SOWQ3GLR2BGMZEHXAVIRZA4KVWLTJJFC7MGXUA74P7UJVSGZ",
				Thresholds: []model.ThresholdDiff{
					{Tier: "medium", Old: 1, New: 2},
				},
				Signers: []model.SignerDiff{
					{Key: "GBK4NFJ7SVMUNPBIYBC4WNMCTKI6Z66MYYWZQSSLQNOSUSTMKVUKE7M3", Type: model.SignerEd25519, Weight: 1, Kind: "added"},
				},
				Flags: []model.FlagDiff{
					{Flag: "auth_required", Old: false, New: true},
				},
				HomeDomain: &model.DomainDiff{
					Old: "old.org",
					New: "new.org",
				},
			},
		}
	}
	return d
}

func TestDiffText(t *testing.T) {
	// 1. Clean report
	var bufClean bytes.Buffer
	if err := report.DiffText(&bufClean, sampleDiffReport(false)); err != nil {
		t.Fatalf("DiffText clean failed: %v", err)
	}
	cleanStr := bufClean.String()
	if !strings.Contains(cleanStr, model.BaselineBanner) {
		t.Errorf("clean report missing banner")
	}
	if !strings.Contains(cleanStr, "all accounts match baseline") {
		t.Errorf("clean report missing match confirmation")
	}
	if !strings.Contains(cleanStr, report.Limits) {
		t.Errorf("clean report missing Limits footer")
	}

	// 2. Report with drift
	var bufDrift bytes.Buffer
	if err := report.DiffText(&bufDrift, sampleDiffReport(true)); err != nil {
		t.Fatalf("DiffText drift failed: %v", err)
	}
	driftStr := bufDrift.String()
	if !strings.Contains(driftStr, model.BaselineBanner) {
		t.Errorf("drift report missing banner")
	}
	if !strings.Contains(driftStr, "drift detected from baseline") {
		t.Errorf("drift report missing drift header")
	}
	if !strings.Contains(driftStr, "medium: changed from 1 to 2") {
		t.Errorf("drift report missing threshold change")
	}
	if !strings.Contains(driftStr, "+ added: GBK4NFJ7SVMUNPBIYBC4WNMCTKI6Z66MYYWZQSSLQNOSUSTMKVUKE7M3") {
		t.Errorf("drift report missing signer added")
	}
	if !strings.Contains(driftStr, "auth_required: changed from false to true") {
		t.Errorf("drift report missing flag change")
	}
	if !strings.Contains(driftStr, "home domain: changed from old.org to new.org") {
		t.Errorf("drift report missing home domain change")
	}
}

func TestDiffJSON(t *testing.T) {
	var buf bytes.Buffer
	if err := report.DiffJSON(&buf, sampleDiffReport(true)); err != nil {
		t.Fatalf("DiffJSON failed: %v", err)
	}
	var doc struct {
		model.DiffReport
		Limits string `json:"limits"`
	}
	if err := json.Unmarshal(buf.Bytes(), &doc); err != nil {
		t.Fatalf("unmarshaling DiffJSON output failed: %v", err)
	}
	if doc.Banner != model.BaselineBanner {
		t.Errorf("JSON output missing banner")
	}
	if !doc.HasDiff {
		t.Errorf("JSON output expected HasDiff true")
	}
	if doc.Limits != report.Limits {
		t.Errorf("JSON output missing limits")
	}
}

func TestDiffMarkdown(t *testing.T) {
	var buf bytes.Buffer
	if err := report.DiffMarkdown(&buf, sampleDiffReport(true)); err != nil {
		t.Fatalf("DiffMarkdown failed: %v", err)
	}
	md := buf.String()
	if !strings.Contains(md, "### Baseline Comparison Report") {
		t.Errorf("Markdown output missing header")
	}
	if !strings.Contains(md, model.BaselineBanner) {
		t.Errorf("Markdown output missing banner blockquote")
	}
	if !strings.Contains(md, "**+ Added:**") {
		t.Errorf("Markdown output missing added signer")
	}
}

type failingWriter struct {
	err error
}

func (f failingWriter) Write(_ []byte) (int, error) {
	return 0, f.err
}

func TestDiffJSONBoundaries(t *testing.T) {
	t.Parallel()

	t.Run("writer error propagates", func(t *testing.T) {
		t.Parallel()
		sentinel := errors.New("disk full")
		err := report.DiffJSON(failingWriter{err: sentinel}, sampleDiffReport(false))
		if !errors.Is(err, sentinel) {
			t.Fatalf("DiffJSON error = %v, want %v", err, sentinel)
		}
	})

	t.Run("zero-value diff report encodes with limits and indentation", func(t *testing.T) {
		t.Parallel()
		var buf bytes.Buffer
		if err := report.DiffJSON(&buf, model.DiffReport{}); err != nil {
			t.Fatalf("DiffJSON zero value failed: %v", err)
		}
		raw := buf.String()
		if !strings.HasSuffix(raw, "\n") {
			t.Errorf("DiffJSON output missing trailing newline")
		}
		if !strings.Contains(raw, "\n  \"limits\": ") {
			t.Errorf("DiffJSON output missing two-space indented limits key: %s", raw)
		}
		var doc struct {
			model.DiffReport
			Limits string `json:"limits"`
		}
		if err := json.Unmarshal(buf.Bytes(), &doc); err != nil {
			t.Fatalf("unmarshal zero-value DiffJSON: %v", err)
		}
		if doc.HasDiff {
			t.Errorf("HasDiff = true, want false")
		}
		if doc.Limits != report.Limits {
			t.Errorf("Limits = %q, want %q", doc.Limits, report.Limits)
		}
		if len(doc.Accounts) != 0 {
			t.Errorf("Accounts len = %d, want 0", len(doc.Accounts))
		}
	})

	t.Run("HTML metacharacters are not escaped", func(t *testing.T) {
		t.Parallel()
		d := sampleDiffReport(false)
		d.Network = "net <alpha> & beta"
		var buf bytes.Buffer
		if err := report.DiffJSON(&buf, d); err != nil {
			t.Fatalf("DiffJSON failed: %v", err)
		}
		raw := buf.String()
		if !strings.Contains(raw, "net <alpha> & beta") {
			t.Errorf("expected unescaped HTML characters in output, got: %s", raw)
		}
		if strings.Contains(raw, `\u003c`) || strings.Contains(raw, `\u003e`) || strings.Contains(raw, `\u0026`) {
			t.Errorf("unexpected HTML escape sequence in output: %s", raw)
		}
	})

	t.Run("representative drift report round-trips all fields", func(t *testing.T) {
		t.Parallel()
		want := sampleDiffReport(true)
		var buf bytes.Buffer
		if err := report.DiffJSON(&buf, want); err != nil {
			t.Fatalf("DiffJSON drift failed: %v", err)
		}
		var doc struct {
			model.DiffReport
			Limits string `json:"limits"`
		}
		if err := json.Unmarshal(buf.Bytes(), &doc); err != nil {
			t.Fatalf("unmarshal drift DiffJSON: %v", err)
		}
		if !doc.HasDiff {
			t.Errorf("HasDiff = false, want true")
		}
		if doc.BaselineLedger != want.BaselineLedger || doc.CurrentLedger != want.CurrentLedger {
			t.Errorf("ledgers = (%d, %d), want (%d, %d)",
				doc.BaselineLedger, doc.CurrentLedger, want.BaselineLedger, want.CurrentLedger)
		}
		if doc.ExitCode != want.ExitCode {
			t.Errorf("ExitCode = %d, want %d", doc.ExitCode, want.ExitCode)
		}
		if doc.Limits != report.Limits {
			t.Errorf("Limits = %q, want %q", doc.Limits, report.Limits)
		}
		if len(doc.Accounts) != 1 || doc.Accounts[0].AccountID != want.Accounts[0].AccountID {
			t.Fatalf("Accounts = %+v, want 1 account %s", doc.Accounts, want.Accounts[0].AccountID)
		}
		if doc.Accounts[0].HomeDomain == nil || doc.Accounts[0].HomeDomain.New != "new.org" {
			t.Errorf("HomeDomain = %+v, want new.org", doc.Accounts[0].HomeDomain)
		}
	})
}

type errWriter struct {
	err error
}

func (e errWriter) Write([]byte) (int, error) {
	return 0, e.err
}

func fullDiffReport() model.DiffReport {
	return model.DiffReport{
		Banner:         "Custom review banner",
		ToolVersion:    "v0.2.0\x1b[31m",
		Network:        "Test SDF Network\u200b",
		BaselineLedger: 2000,
		CurrentLedger:  2042,
		HasDiff:        true,
		ExitCode:       model.ExitFindings,
		Accounts: []model.AccountDiff{
			{
				AccountID: "GA7QMISSING",
				Missing:   true,
			},
			{
				AccountID:   "GA7QUNBASELINED",
				Unbaselined: true,
			},
			{
				AccountID: "GA7QINSYNC",
			},
			{
				AccountID: "GA7QDRIFT\x1b[31m",
				Thresholds: []model.ThresholdDiff{
					{Tier: "high", Old: 2, New: 1},
				},
				Signers: []model.SignerDiff{
					{Key: "GBADDED", Type: model.SignerEd25519, Weight: 2, Kind: "added"},
					{Key: "GBREMOVED", Type: model.SignerPreAuthTx, Weight: 1, Kind: "removed"},
					{Key: "GBCHANGED", Type: model.SignerHashX, OldWeight: 1, Weight: 5, Kind: "weight_changed"},
				},
				Flags: []model.FlagDiff{
					{Flag: "auth_revocable", Old: true, New: false},
				},
				HomeDomain: &model.DomainDiff{
					Old: "",
					New: "after.example.org",
				},
			},
			{
				AccountID: "GA7QDOMAINCLEARED",
				HomeDomain: &model.DomainDiff{
					Old: "before.example.org",
					New: "",
				},
			},
		},
	}
}

func TestDiffTextBoundary(t *testing.T) {
	t.Parallel()

	t.Run("writer error is returned on no-diff path", func(t *testing.T) {
		t.Parallel()
		writeErr := errors.New("disk full")
		err := report.DiffText(errWriter{err: writeErr}, model.DiffReport{})
		if !errors.Is(err, writeErr) {
			t.Fatalf("DiffText(errWriter, empty) error = %v, want %v", err, writeErr)
		}
	})

	t.Run("writer error is returned on diff path", func(t *testing.T) {
		t.Parallel()
		writeErr := errors.New("broken pipe")
		err := report.DiffText(errWriter{err: writeErr}, fullDiffReport())
		if !errors.Is(err, writeErr) {
			t.Fatalf("DiffText(errWriter, drift) error = %v, want %v", err, writeErr)
		}
	})

	t.Run("zero value report uses default banner and no-drift body", func(t *testing.T) {
		t.Parallel()
		var buf bytes.Buffer
		if err := report.DiffText(&buf, model.DiffReport{}); err != nil {
			t.Fatalf("DiffText(empty) failed: %v", err)
		}
		out := buf.String()
		for _, want := range []string{
			"=== BASELINE REVIEW BANNER ===\n" + model.BaselineBanner + "\n==============================",
			"Gauge  (baseline diff)",
			"network: ",
			"baseline ledger: 0 | current ledger: 0",
			"all accounts match baseline (no drift detected)",
			report.Limits,
		} {
			if !strings.Contains(out, want) {
				t.Errorf("DiffText(empty) missing %q in:\n%s", want, out)
			}
		}
		if strings.Contains(out, "drift detected from baseline:") {
			t.Errorf("DiffText(empty) unexpectedly reported drift:\n%s", out)
		}
	})

	t.Run("representative multi-account drift renders every branch and sanitizes strings", func(t *testing.T) {
		t.Parallel()
		var buf bytes.Buffer
		if err := report.DiffText(&buf, fullDiffReport()); err != nil {
			t.Fatalf("DiffText(full) failed: %v", err)
		}
		out := buf.String()
		for _, want := range []string{
			"Custom review banner",
			"Gauge v0.2.0 (baseline diff)",
			"network: Test SDF Network",
			"baseline ledger: 2000 | current ledger: 2042",
			"drift detected from baseline:",
			"account GA7QMISSING: missing on chain",
			"account GA7QUNBASELINED: not present in baseline",
			"account GA7QINSYNC: in sync",
			"account GA7QDRIFT:",
			"high: changed from 2 to 1",
			"+ added: GBADDED (weight: 2, type: ed25519)",
			"- removed: GBREMOVED (weight: 1, type: pre_auth_tx)",
			"~ weight changed: GBCHANGED from 1 to 5 (type: hash_x)",
			"auth_revocable: changed from true to false",
			"home domain: changed from (none) to after.example.org",
			"home domain: changed from before.example.org to (none)",
			report.Limits,
		} {
			if !strings.Contains(out, want) {
				t.Errorf("DiffText(full) missing %q in:\n%s", want, out)
			}
		}
		for _, forbidden := range []string{"\x1b", "\u200b"} {
			if strings.Contains(out, forbidden) {
				t.Errorf("DiffText(full) kept unsanitized sequence %q", forbidden)
			}
		}
	})
}

func TestDiffMarkdownBoundary(t *testing.T) {
	t.Parallel()

	t.Run("writer error is returned on no-diff path", func(t *testing.T) {
		t.Parallel()
		writeErr := errors.New("disk full")
		err := report.DiffMarkdown(errWriter{err: writeErr}, model.DiffReport{})
		if !errors.Is(err, writeErr) {
			t.Fatalf("DiffMarkdown(errWriter, empty) error = %v, want %v", err, writeErr)
		}
	})

	t.Run("writer error is returned on diff path", func(t *testing.T) {
		t.Parallel()
		writeErr := errors.New("broken pipe")
		err := report.DiffMarkdown(errWriter{err: writeErr}, fullDiffReport())
		if !errors.Is(err, writeErr) {
			t.Fatalf("DiffMarkdown(errWriter, drift) error = %v, want %v", err, writeErr)
		}
	})

	t.Run("zero value report uses default banner and no-drift status", func(t *testing.T) {
		t.Parallel()
		var buf bytes.Buffer
		if err := report.DiffMarkdown(&buf, model.DiffReport{}); err != nil {
			t.Fatalf("DiffMarkdown(empty) failed: %v", err)
		}
		out := buf.String()
		for _, want := range []string{
			"### Baseline Comparison Report",
			"> **Warning (Baseline Review):** ",
			model.BaselineBanner,
			"- **Baseline Ledger:** `0`",
			"- **Current Ledger:** `0`",
			"**Status:** All accounts match baseline (no drift detected).",
			"---",
		} {
			if !strings.Contains(out, want) {
				t.Errorf("DiffMarkdown(empty) missing %q in:\n%s", want, out)
			}
		}
		if strings.Contains(out, "#### Drift Summary") {
			t.Errorf("DiffMarkdown(empty) unexpectedly rendered drift summary:\n%s", out)
		}
	})

	t.Run("representative multi-account drift renders every branch and sanitizes strings", func(t *testing.T) {
		t.Parallel()
		var buf bytes.Buffer
		if err := report.DiffMarkdown(&buf, fullDiffReport()); err != nil {
			t.Fatalf("DiffMarkdown(full) failed: %v", err)
		}
		out := buf.String()
		for _, want := range []string{
			"### Baseline Comparison Report",
			"> **Warning (Baseline Review):** Custom review banner",
			"- **Network:** `Test SDF Network`",
			"- **Baseline Ledger:** `2000`",
			"- **Current Ledger:** `2042`",
			"#### Drift Summary",
			"##### Account `GA7QMISSING`\n\n- **Status:** Missing on chain",
			"##### Account `GA7QUNBASELINED`\n\n- **Status:** Not present in baseline",
			"##### Account `GA7QINSYNC`\n\n- **Status:** In sync with baseline",
			"##### Account `GA7QDRIFT`",
			"- **Threshold Changes:**",
			"  - `high`: changed from `2` to `1`",
			"- **Signer Changes:**",
			"  - **+ Added:** `GBADDED` (weight: 2, type: `ed25519`)",
			"  - **- Removed:** `GBREMOVED` (weight: 1, type: `pre\\_auth\\_tx`)",
			"  - **~ Weight Changed:** `GBCHANGED` from `1` to `5` (type: `hash\\_x`)",
			"- **Flag Changes:**",
			"  - `auth\\_revocable`: changed from `true` to `false`",
			"- **Home Domain:** changed from `` to `after.example.org`",
			"- **Home Domain:** changed from `before.example.org` to ``",
			"---",
		} {
			if !strings.Contains(out, want) {
				t.Errorf("DiffMarkdown(full) missing %q in:\n%s", want, out)
			}
		}
		for _, forbidden := range []string{"\x1b", "\u200b"} {
			if strings.Contains(out, forbidden) {
				t.Errorf("DiffMarkdown(full) kept unsanitized sequence %q", forbidden)
			}
		}
	})
}
