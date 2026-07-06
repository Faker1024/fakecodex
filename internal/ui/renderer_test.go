package ui

import (
	"strings"
	"testing"

	"fakecodex/internal/scenario"
)

func TestNoColorRendererContainsNoANSI(t *testing.T) {
	renderer := NewRenderer(true, false)
	output := renderer.Event(scenario.Event{Type: scenario.EventComplete, Text: "done"}, 80)
	if strings.Contains(output, "\x1b[") {
		t.Fatalf("unexpected ANSI sequence in %q", output)
	}
	if !strings.Contains(output, "✓ done") {
		t.Fatalf("missing success text in %q", output)
	}
}

func TestASCIIRendererUsesPortableSymbols(t *testing.T) {
	renderer := NewRenderer(true, true)
	output := renderer.Event(scenario.Event{Type: scenario.EventComplete, Text: "done"}, 80)
	if !strings.Contains(output, "OK done") || strings.Contains(output, "✓") {
		t.Fatalf("unexpected ASCII output %q", output)
	}
	combined := renderer.Header("test", "/tmp", 80) + renderer.IdleHint() + renderer.Active("⣾", nil, "", 80)
	for _, symbol := range []string{"·", "⣾"} {
		if strings.Contains(combined, symbol) {
			t.Fatalf("ASCII output contains %q: %q", symbol, combined)
		}
	}
}

func TestDiffReplacementUsesStableLineNumber(t *testing.T) {
	renderer := NewRenderer(true, false)
	output := renderer.Event(scenario.Event{
		Type: scenario.EventDiff,
		Diff: &scenario.DiffPayload{
			Path: "file.go", OldStart: 42,
			Lines: []string{"- old", "+ new"},
		},
	}, 80)
	if !strings.Contains(output, "  42 - old") || !strings.Contains(output, "  42 + new") {
		t.Fatalf("unexpected line numbers:\n%s", output)
	}
}

func TestNarrowDiffOmitsLineNumbers(t *testing.T) {
	renderer := NewRenderer(true, false)
	output := renderer.Event(scenario.Event{
		Type: scenario.EventDiff,
		Diff: &scenario.DiffPayload{Path: "file.go", OldStart: 42, Lines: []string{"+ new"}},
	}, 40)
	if strings.Contains(output, "42") {
		t.Fatalf("narrow output should omit line numbers:\n%s", output)
	}
}
