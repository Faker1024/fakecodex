package app

import (
	"bytes"
	"strings"
	"testing"

	"fakecodex/internal/scenario"
	"fakecodex/internal/ui"
	"fakecodex/scenarios"
)

func TestRunPlainScenario(t *testing.T) {
	var output bytes.Buffer
	err := RunPlain(&output, PlainConfig{
		Store: scenario.NewStore(scenarios.Builtins), Renderer: ui.NewRenderer(true, true),
		Version: "test", WorkingDir: "/tmp/demo", ScenarioName: "fix-login",
	})
	if err != nil {
		t.Fatal(err)
	}
	text := output.String()
	for _, expected := range []string{"SIMULATION", "internal/auth/token.go", "12 passed", "OK Corrected"} {
		if !strings.Contains(text, expected) {
			t.Fatalf("missing %q in output:\n%s", expected, text)
		}
	}
	if strings.Contains(text, "\x1b[") {
		t.Fatal("plain output contains ANSI sequences")
	}
}

func TestRunPlainRequiresInput(t *testing.T) {
	var output bytes.Buffer
	err := RunPlain(&output, PlainConfig{
		Store: scenario.NewStore(scenarios.Builtins), Renderer: ui.NewRenderer(true, true),
	})
	if err == nil || !strings.Contains(err.Error(), "interactive terminal required") {
		t.Fatalf("expected terminal error, got %v", err)
	}
}
