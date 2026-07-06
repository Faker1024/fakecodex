package scenario_test

import (
	"strings"
	"testing"
	"testing/fstest"

	"fakecodex/internal/scenario"
	"fakecodex/scenarios"
)

func TestStoreListsAndRoutesBuiltins(t *testing.T) {
	store := scenario.NewStore(scenarios.Builtins)
	items, err := store.List()
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 4 {
		t.Fatalf("expected 4 builtins, got %d", len(items))
	}

	selected, err := store.Route("请帮我修复登录 token 过期问题")
	if err != nil {
		t.Fatal(err)
	}
	if selected.Name != "fix-login" {
		t.Fatalf("expected fix-login, got %q", selected.Name)
	}

	fallback, err := store.Route("do something unrelated")
	if err != nil {
		t.Fatal(err)
	}
	if fallback.Name != "general" {
		t.Fatalf("expected general fallback, got %q", fallback.Name)
	}
}

func TestDecodeRejectsUnknownFields(t *testing.T) {
	data := []byte(`{
        "schema_version": 1,
        "name": "sample",
        "title": "Sample",
        "unexpected": true,
        "events": [{"type": "complete", "text": "done"}]
    }`)
	_, err := scenario.Decode("test.json", data)
	if err == nil || !strings.Contains(err.Error(), "unknown field") {
		t.Fatalf("expected unknown field error, got %v", err)
	}
}

func TestDecodeAppendsFailureToUnfinishedScenario(t *testing.T) {
	data := []byte(`{
        "schema_version": 1,
        "name": "sample",
        "title": "Sample",
        "events": [{"type": "notice", "text": "hello"}]
    }`)
	value, err := scenario.Decode("test.json", data)
	if err != nil {
		t.Fatal(err)
	}
	last := value.Events[len(value.Events)-1]
	if last.Type != scenario.EventFail {
		t.Fatalf("expected appended fail event, got %q", last.Type)
	}
}

func TestLoadSuggestsNearbyName(t *testing.T) {
	files := fstest.MapFS{
		"builtin/general.json": &fstest.MapFile{Data: []byte(`{
            "schema_version": 1,
            "name": "general",
            "title": "General",
            "events": [{"type": "complete", "text": "done"}]
        }`)},
	}
	store := scenario.NewStore(files)
	_, err := store.Load("generl")
	if err == nil || !strings.Contains(err.Error(), `did you mean "general"`) {
		t.Fatalf("expected suggestion, got %v", err)
	}
}

func TestValidateReportsEventNumber(t *testing.T) {
	data := []byte(`{
        "schema_version": 1,
        "name": "sample",
        "title": "Sample",
        "events": [{"type": "tool_start"}]
    }`)
	_, err := scenario.Decode("test.json", data)
	if err == nil || !strings.Contains(err.Error(), "event 1") {
		t.Fatalf("expected event index, got %v", err)
	}
}
