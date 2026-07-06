package simulation

import (
	"testing"
	"time"

	"fakecodex/internal/scenario"
)

func sampleScenario() *scenario.Scenario {
	return &scenario.Scenario{
		Name: "sample",
		Events: []scenario.Event{
			{Type: scenario.EventThinking, Text: "one", DelayMS: 100, DurationMS: 200},
			{Type: scenario.EventComplete, Text: "done"},
		},
	}
}

func TestEngineAdvancesInOrder(t *testing.T) {
	engine := New(sampleScenario(), 1, 7, 11)
	first, ok := engine.Next()
	if !ok || first.Text != "one" {
		t.Fatalf("unexpected first event: %#v, %v", first, ok)
	}
	second, ok := engine.Next()
	if !ok || second.Type != scenario.EventComplete {
		t.Fatalf("unexpected second event: %#v, %v", second, ok)
	}
	if _, ok := engine.Next(); ok {
		t.Fatal("expected engine to be exhausted")
	}
	if engine.Generation() != 7 || engine.ScenarioName() != "sample" {
		t.Fatal("engine metadata changed unexpectedly")
	}
}

func TestEngineSeedIsDeterministic(t *testing.T) {
	a := New(sampleScenario(), 1, 1, 99)
	b := New(sampleScenario(), 1, 1, 99)
	aEvent, _ := a.Next()
	bEvent, _ := b.Next()
	if aEvent.DelayMS != bEvent.DelayMS || aEvent.DurationMS != bEvent.DurationMS {
		t.Fatalf("same seed produced different timing: %#v %#v", aEvent, bEvent)
	}

	c := New(sampleScenario(), 1, 1, 100)
	cEvent, _ := c.Next()
	if aEvent.DelayMS == cEvent.DelayMS && aEvent.DurationMS == cEvent.DurationMS {
		t.Fatal("different seeds unexpectedly produced identical timing")
	}
}

func TestEngineSpeedScalesDurations(t *testing.T) {
	fast := New(sampleScenario(), 2, 1, 42)
	slow := New(sampleScenario(), 1, 1, 42)
	fastEvent, _ := fast.Next()
	slowEvent, _ := slow.Next()
	if fast.Duration(fastEvent) != slow.Duration(slowEvent)/2 {
		t.Fatalf("speed did not scale duration: fast=%s slow=%s", fast.Duration(fastEvent), slow.Duration(slowEvent))
	}
	if fast.StreamDelay() != slow.StreamDelay()/2 {
		t.Fatalf("speed did not scale stream delay: fast=%s slow=%s", fast.StreamDelay(), slow.StreamDelay())
	}
}

func TestInvalidSpeedFallsBackToOne(t *testing.T) {
	engine := New(sampleScenario(), -2, 1, 1)
	event, _ := engine.Next()
	if engine.Duration(event) <= 0 {
		t.Fatal("invalid speed produced non-positive duration")
	}
}

func TestEngineSelectsVariantsWithoutMutatingScenario(t *testing.T) {
	value := &scenario.Scenario{
		Name: "variants",
		Events: []scenario.Event{{
			Type:         scenario.EventToolStart,
			Text:         "base",
			TextVariants: []string{"first", "second", "third"},
			Tool: &scenario.ToolPayload{
				Name: "search", Summary: "base summary", SummaryVariants: []string{"search files", "trace symbols"},
			},
		}},
	}
	a := New(value, 1, 1, 77)
	b := New(value, 1, 1, 77)
	aEvent, _ := a.Next()
	bEvent, _ := b.Next()
	if aEvent.Text != bEvent.Text || aEvent.Tool.Summary != bEvent.Tool.Summary {
		t.Fatalf("same seed selected different variants: %#v %#v", aEvent, bEvent)
	}
	if aEvent.Text == "base" || aEvent.Tool.Summary == "base summary" {
		t.Fatalf("variant was not selected: %#v", aEvent)
	}
	if value.Events[0].Text != "base" || value.Events[0].Tool.Summary != "base summary" {
		t.Fatal("variant selection mutated the source scenario")
	}
}

func TestEngineAddsRandomWaitsToEvents(t *testing.T) {
	value := &scenario.Scenario{
		Name: "waits",
		Events: []scenario.Event{{
			Type: scenario.EventToolStart,
			Tool: &scenario.ToolPayload{Name: "search"},
		}},
	}
	engine := New(value, 1, 1, 123)
	event, _ := engine.Next()
	if event.DelayMS < 650 || event.DelayMS > 1800 {
		t.Fatalf("tool delay is outside the expected range: %dms", event.DelayMS)
	}
	if engine.StreamDelay() < 45*time.Millisecond || engine.StreamDelay() > 120*time.Millisecond {
		t.Fatalf("stream delay is outside the expected range: %s", engine.StreamDelay())
	}
	if engine.LoopDelay() < 1800*time.Millisecond || engine.LoopDelay() > 4500*time.Millisecond {
		t.Fatalf("loop delay is outside the expected range: %s", engine.LoopDelay())
	}
}
