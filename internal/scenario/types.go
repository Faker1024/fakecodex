package scenario

// EventType identifies how an event behaves and renders.
type EventType string

const (
	EventAssistantStart EventType = "assistant_start"
	EventAssistantChunk EventType = "assistant_chunk"
	EventThinking       EventType = "thinking"
	EventToolStart      EventType = "tool_start"
	EventToolOutput     EventType = "tool_output"
	EventDiff           EventType = "diff"
	EventApproval       EventType = "approval"
	EventNotice         EventType = "notice"
	EventComplete       EventType = "complete"
	EventFail           EventType = "fail"
	EventPause          EventType = "pause"
)

// ToolPayload describes a simulated tool invocation. It is display data only.
type ToolPayload struct {
	Name            string   `json:"name"`
	Summary         string   `json:"summary,omitempty"`
	SummaryVariants []string `json:"summary_variants,omitempty"`
	Command         string   `json:"command,omitempty"`
}

// DiffPayload describes a simulated unified diff.
type DiffPayload struct {
	Path     string        `json:"path"`
	OldStart int           `json:"old_start,omitempty"`
	Lines    []string      `json:"lines"`
	Variants []DiffVariant `json:"variants,omitempty"`
}

type DiffVariant struct {
	Path     string   `json:"path"`
	OldStart int      `json:"old_start,omitempty"`
	Lines    []string `json:"lines"`
}

// Event is a single step in a scenario.
type Event struct {
	Type         EventType      `json:"type"`
	DelayMS      int            `json:"delay_ms,omitempty"`
	DurationMS   int            `json:"duration_ms,omitempty"`
	Text         string         `json:"text,omitempty"`
	TextVariants []string       `json:"text_variants,omitempty"`
	Tool         *ToolPayload   `json:"tool,omitempty"`
	Diff         *DiffPayload   `json:"diff,omitempty"`
	Meta         map[string]any `json:"meta,omitempty"`
}

// Scenario is a validated sequence of simulation events.
type Scenario struct {
	SchemaVersion int      `json:"schema_version"`
	Name          string   `json:"name"`
	Title         string   `json:"title"`
	Match         []string `json:"match,omitempty"`
	Events        []Event  `json:"events"`
}

// Summary is the public metadata shown by --list.
type Summary struct {
	Name  string
	Title string
}
