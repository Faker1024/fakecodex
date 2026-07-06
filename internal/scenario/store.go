package scenario

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

const (
	SchemaVersion  = 1
	maxFileSize    = 1 << 20
	maxEvents      = 500
	maxTextLength  = 32 << 10
	maxDurationMS  = 10 * 60 * 1000
	builtinPattern = "builtin/*.json"
)

// Store loads and routes embedded or explicitly requested local scenarios.
type Store struct {
	builtins fs.FS
}

func NewStore(builtins fs.FS) *Store {
	return &Store{builtins: builtins}
}

func (s *Store) List() ([]Summary, error) {
	paths, err := fs.Glob(s.builtins, builtinPattern)
	if err != nil {
		return nil, fmt.Errorf("list embedded scenarios: %w", err)
	}

	items := make([]Summary, 0, len(paths))
	for _, path := range paths {
		data, err := fs.ReadFile(s.builtins, path)
		if err != nil {
			return nil, fmt.Errorf("read embedded scenario %q: %w", path, err)
		}
		scenario, err := Decode(path, data)
		if err != nil {
			return nil, err
		}
		items = append(items, Summary{Name: scenario.Name, Title: scenario.Title})
	}
	sort.Slice(items, func(i, j int) bool { return items[i].Name < items[j].Name })
	return items, nil
}

func (s *Store) Load(nameOrPath string) (*Scenario, error) {
	nameOrPath = strings.TrimSpace(nameOrPath)
	if nameOrPath == "" {
		return nil, errors.New("scenario name is empty")
	}

	builtinPath := "builtin/" + strings.TrimSuffix(nameOrPath, ".json") + ".json"
	if data, err := fs.ReadFile(s.builtins, builtinPath); err == nil {
		return Decode(builtinPath, data)
	}

	info, err := os.Stat(nameOrPath)
	if err != nil {
		return nil, fmt.Errorf("scenario %q not found%s", nameOrPath, s.suggestion(nameOrPath))
	}
	if info.IsDir() {
		return nil, fmt.Errorf("scenario %q is a directory", nameOrPath)
	}
	if info.Size() > maxFileSize {
		return nil, fmt.Errorf("scenario %q exceeds the %d byte limit", nameOrPath, maxFileSize)
	}
	data, err := os.ReadFile(nameOrPath)
	if err != nil {
		return nil, fmt.Errorf("read scenario %q: %w", nameOrPath, err)
	}
	return Decode(filepath.Clean(nameOrPath), data)
}

func (s *Store) Route(prompt string) (*Scenario, error) {
	items, err := s.List()
	if err != nil {
		return nil, err
	}

	prompt = strings.ToLower(prompt)
	bestName := ""
	bestScore := 0
	for _, item := range items {
		if item.Name == "general" {
			continue
		}
		candidate, err := s.Load(item.Name)
		if err != nil {
			return nil, err
		}
		score := 0
		for _, keyword := range candidate.Match {
			if keyword != "" && strings.Contains(prompt, strings.ToLower(keyword)) {
				score++
			}
		}
		if score > bestScore || score == bestScore && score > 0 && candidate.Name < bestName {
			bestName = candidate.Name
			bestScore = score
		}
	}
	if bestName == "" {
		bestName = "general"
	}
	return s.Load(bestName)
}

func Decode(source string, data []byte) (*Scenario, error) {
	if len(data) > maxFileSize {
		return nil, fmt.Errorf("scenario %q exceeds the %d byte limit", source, maxFileSize)
	}

	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	var value Scenario
	if err := decoder.Decode(&value); err != nil {
		return nil, fmt.Errorf("decode scenario %q: %w", source, err)
	}
	if err := ensureEOF(decoder); err != nil {
		return nil, fmt.Errorf("decode scenario %q: %w", source, err)
	}
	if err := Validate(&value); err != nil {
		return nil, fmt.Errorf("invalid scenario %q: %w", source, err)
	}
	return &value, nil
}

func ensureEOF(decoder *json.Decoder) error {
	var extra any
	if err := decoder.Decode(&extra); err == io.EOF {
		return nil
	} else if err != nil {
		return err
	}
	return errors.New("multiple JSON values are not allowed")
}

func Validate(value *Scenario) error {
	if value.SchemaVersion != SchemaVersion {
		return fmt.Errorf("unsupported schema_version %d", value.SchemaVersion)
	}
	if value.Name == "" {
		return errors.New("name is required")
	}
	for _, r := range value.Name {
		if !(r == '-' || r == '_' || r >= 'a' && r <= 'z' || r >= '0' && r <= '9') {
			return errors.New("name may contain only lowercase letters, numbers, '-' and '_'")
		}
	}
	if len(value.Events) == 0 {
		return errors.New("events must not be empty")
	}
	if len(value.Events) > maxEvents {
		return fmt.Errorf("events exceeds the %d item limit", maxEvents)
	}

	for i := range value.Events {
		if err := validateEvent(&value.Events[i]); err != nil {
			return fmt.Errorf("event %d: %w", i+1, err)
		}
	}
	last := value.Events[len(value.Events)-1].Type
	if last != EventComplete && last != EventFail {
		value.Events = append(value.Events, Event{
			Type: EventFail,
			Text: "Scenario ended without a completion event",
		})
	}
	return nil
}

func validateEvent(event *Event) error {
	validTypes := map[EventType]bool{
		EventAssistantStart: true, EventAssistantChunk: true, EventThinking: true,
		EventToolStart: true, EventToolOutput: true, EventDiff: true,
		EventApproval: true, EventNotice: true, EventComplete: true,
		EventFail: true, EventPause: true,
	}
	if !validTypes[event.Type] {
		return fmt.Errorf("unknown type %q", event.Type)
	}
	if event.DelayMS < 0 || event.DelayMS > maxDurationMS {
		return fmt.Errorf("delay_ms must be between 0 and %d", maxDurationMS)
	}
	if event.DurationMS < 0 || event.DurationMS > maxDurationMS {
		return fmt.Errorf("duration_ms must be between 0 and %d", maxDurationMS)
	}
	if len(event.Text) > maxTextLength {
		return fmt.Errorf("text exceeds the %d byte limit", maxTextLength)
	}
	if len(event.TextVariants) > 20 {
		return errors.New("text_variants exceeds the 20 item limit")
	}
	for _, variant := range event.TextVariants {
		if len(variant) > maxTextLength {
			return fmt.Errorf("text variant exceeds the %d byte limit", maxTextLength)
		}
	}
	if event.Type == EventToolStart && (event.Tool == nil || event.Tool.Name == "") {
		return errors.New("tool_start requires tool.name")
	}
	if event.Tool != nil && len(event.Tool.SummaryVariants) > 20 {
		return errors.New("tool summary_variants exceeds the 20 item limit")
	}
	if event.Type == EventDiff {
		if event.Diff == nil || event.Diff.Path == "" || len(event.Diff.Lines) == 0 {
			return errors.New("diff requires path and lines")
		}
		if len(event.Diff.Lines) > maxEvents {
			return fmt.Errorf("diff lines exceeds the %d item limit", maxEvents)
		}
		if len(event.Diff.Variants) > 20 {
			return errors.New("diff variants exceeds the 20 item limit")
		}
		for i, variant := range event.Diff.Variants {
			if variant.Path == "" || len(variant.Lines) == 0 {
				return fmt.Errorf("diff variant %d requires path and lines", i+1)
			}
		}
	}
	return nil
}

func (s *Store) suggestion(input string) string {
	items, err := s.List()
	if err != nil || len(items) == 0 {
		return ""
	}
	input = strings.ToLower(strings.TrimSuffix(filepath.Base(input), ".json"))
	bestName := ""
	bestDistance := int(^uint(0) >> 1)
	for _, item := range items {
		distance := editDistance(input, item.Name)
		if distance < bestDistance {
			bestDistance = distance
			bestName = item.Name
		}
	}
	if bestDistance <= 3 {
		return fmt.Sprintf(" (did you mean %q?)", bestName)
	}
	return ""
}

func editDistance(a, b string) int {
	aRunes := []rune(a)
	bRunes := []rune(b)
	previous := make([]int, len(bRunes)+1)
	for j := range previous {
		previous[j] = j
	}
	for i, ra := range aRunes {
		current := make([]int, len(previous))
		current[0] = i + 1
		for j, rb := range bRunes {
			cost := 0
			if ra != rb {
				cost = 1
			}
			current[j+1] = min(current[j]+1, previous[j+1]+1, previous[j]+cost)
		}
		previous = current
	}
	return previous[len(previous)-1]
}
