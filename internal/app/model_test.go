package app

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"fakecodex/internal/scenario"
	"fakecodex/internal/ui"
	"fakecodex/scenarios"
)

func testModel() Model {
	return New(Config{
		Store:      scenario.NewStore(scenarios.Builtins),
		Renderer:   ui.NewRenderer(true, true),
		Version:    "test",
		WorkingDir: "/tmp/demo",
		Speed:      1,
		Seed:       1,
	})
}

func TestNewModelStartsWithFocusedInput(t *testing.T) {
	model := testModel()
	if !model.input.Focused() {
		t.Fatal("initial input is not focused")
	}
	if model.initCmd == nil {
		t.Fatal("initial cursor command is missing")
	}
	updated, _ := model.Update(tea.KeyPressMsg(tea.Key{Code: 'h', Text: "h"}))
	if value := updated.(Model).input.Value(); value != "h" {
		t.Fatalf("focused input ignored keyboard text: %q", value)
	}
}

func TestSubmitStartsRoutedScenario(t *testing.T) {
	model := testModel()
	model.input.SetValue("修复登录 token")
	updated, cmd := model.submit()
	result := updated.(Model)
	if cmd == nil {
		t.Fatal("submit did not schedule work")
	}
	if result.state != StateRunning || result.engine.ScenarioName() != "fix-login" {
		t.Fatalf("unexpected running state: state=%v scenario=%q", result.state, result.engine.ScenarioName())
	}
	if len(result.history) != 1 || result.input.Value() != "" {
		t.Fatalf("input history was not updated: %#v", result.history)
	}
}

func TestConfiguredScenarioAutoStarts(t *testing.T) {
	model := testModel()
	model.forcedScenario = "build-feature"
	updated, cmd := model.Update(autoStartMsg{})
	result := updated.(Model)
	if cmd == nil || result.state != StateRunning || result.engine.ScenarioName() != "build-feature" {
		t.Fatalf("configured scenario did not auto-start: state=%v scenario=%q", result.state, result.engine.ScenarioName())
	}
}

func TestInterruptInvalidatesPendingMessages(t *testing.T) {
	model := testModel()
	model.state = StateRunning
	model.generation = 4
	updated, cmd := model.interrupt()
	result := updated.(Model)
	if result.state != StateIdle || result.generation != 5 || result.active != nil {
		t.Fatalf("unexpected interrupt state: %#v", result)
	}
	if cmd == nil {
		t.Fatal("interrupt did not emit output")
	}

	stale := eventStartMsg{
		generation: 4,
		event:      scenario.Event{Type: scenario.EventThinking, Text: "stale"},
	}
	after, _ := result.Update(stale)
	if after.(Model).active != nil {
		t.Fatal("stale event was accepted after interrupt")
	}
}

func TestSlashCommandsUpdateSettings(t *testing.T) {
	model := testModel()
	updated, _ := model.handleSlash("/speed 2.5")
	model = updated.(Model)
	if model.speed != 2.5 {
		t.Fatalf("speed not updated: %f", model.speed)
	}

	updated, _ = model.handleSlash("/scenario fix-login")
	model = updated.(Model)
	if model.forcedScenario != "fix-login" {
		t.Fatalf("scenario not updated: %q", model.forcedScenario)
	}

	updated, _ = model.handleSlash("/scenario auto")
	if updated.(Model).forcedScenario != "" {
		t.Fatal("auto routing was not restored")
	}
}

func TestHistoryPreservesDraft(t *testing.T) {
	model := testModel()
	model.history = []string{"first", "second"}
	model.input.SetValue("draft")
	model.historyUp()
	if model.input.Value() != "second" {
		t.Fatalf("expected second history entry, got %q", model.input.Value())
	}
	model.historyUp()
	if model.input.Value() != "first" {
		t.Fatalf("expected first history entry, got %q", model.input.Value())
	}
	model.historyDown()
	model.historyDown()
	if model.input.Value() != "draft" {
		t.Fatalf("expected draft restoration, got %q", model.input.Value())
	}
}

func TestResizeAndView(t *testing.T) {
	model := testModel()
	updated, _ := model.Update(tea.WindowSizeMsg{Width: 40, Height: 20})
	model = updated.(Model)
	if model.width != 40 {
		t.Fatalf("width not updated: %d", model.width)
	}
	if view := model.View().Content; !strings.Contains(view, "/help") {
		t.Fatalf("idle view missing help hint: %q", view)
	}

	model.state = StateRunning
	model.active = &scenario.Event{Type: scenario.EventThinking, Text: "working"}
	if view := model.View().Content; !strings.Contains(view, "Esc to interrupt") {
		t.Fatalf("running view missing interrupt hint: %q", view)
	}
}

func TestCompleteEventReturnsToIdle(t *testing.T) {
	model := testModel()
	model.state = StateRunning
	model.generation = 1
	model.active = &scenario.Event{Type: scenario.EventComplete, Text: "done"}
	updated, cmd := model.finishActive()
	result := updated.(Model)
	if result.state != StateIdle || result.active != nil {
		t.Fatalf("completion did not return to idle: %#v", result)
	}
	if cmd == nil {
		t.Fatal("completion did not emit output")
	}
}

func TestCompleteEventRestartsWhenLooping(t *testing.T) {
	model := testModel()
	selected, err := model.store.Load("fix-login")
	if err != nil {
		t.Fatal(err)
	}
	model.loop = true
	model.state = StateRunning
	model.generation = 1
	model.current = selected
	model.active = &scenario.Event{Type: scenario.EventComplete, Text: "done"}
	updated, cmd := model.finishActive()
	result := updated.(Model)
	if result.state != StateRunning || result.iteration != 2 || result.generation != 2 {
		t.Fatalf("loop did not restart: state=%v iteration=%d generation=%d", result.state, result.iteration, result.generation)
	}
	if cmd == nil {
		t.Fatal("loop restart was not scheduled")
	}
}
