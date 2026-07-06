package ui

import (
	"fmt"
	"strings"

	"charm.land/lipgloss/v2"

	"fakecodex/internal/platform"
	"fakecodex/internal/scenario"
)

type Symbols struct {
	Bullet    string
	Branch    string
	Success   string
	Failure   string
	Prompt    string
	Interrupt string
	Separator string
}

type Renderer struct {
	noColor bool
	ascii   bool
	symbols Symbols

	muted   lipgloss.Style
	active  lipgloss.Style
	success lipgloss.Style
	warning lipgloss.Style
	failure lipgloss.Style
	added   lipgloss.Style
	removed lipgloss.Style
	bold    lipgloss.Style
}

func NewRenderer(noColor, ascii bool) Renderer {
	symbols := Symbols{
		Bullet: "•", Branch: "└", Success: "✓", Failure: "✗", Prompt: ">", Interrupt: "■", Separator: "  ·  ",
	}
	if ascii {
		symbols = Symbols{
			Bullet: "*", Branch: "+-", Success: "OK", Failure: "X", Prompt: ">", Interrupt: "!", Separator: "  |  ",
		}
	}
	return Renderer{
		noColor: noColor,
		ascii:   ascii,
		symbols: symbols,
		muted:   lipgloss.NewStyle().Foreground(lipgloss.Color("245")),
		active:  lipgloss.NewStyle().Foreground(lipgloss.Color("45")),
		success: lipgloss.NewStyle().Foreground(lipgloss.Color("42")),
		warning: lipgloss.NewStyle().Foreground(lipgloss.Color("220")),
		failure: lipgloss.NewStyle().Foreground(lipgloss.Color("196")),
		added:   lipgloss.NewStyle().Foreground(lipgloss.Color("42")),
		removed: lipgloss.NewStyle().Foreground(lipgloss.Color("203")),
		bold:    lipgloss.NewStyle().Bold(true),
	}
}

func (r Renderer) Prompt() string {
	return r.activeText(r.symbols.Prompt) + " "
}

func (r Renderer) Header(version, workdir string, width int) string {
	versionText := "FakeCodex " + version
	badge := r.warningText("SIMULATION")
	parts := []string{r.boldText(versionText), badge}
	if compact := platform.CompactWorkingDir(workdir, width); compact != "" {
		parts = append(parts, r.mutedText("workspace: "+compact))
	}
	return strings.Join(parts, r.mutedText(r.symbols.Separator)) + "\n"
}

func (r Renderer) User(text string, width int) string {
	return r.wrap(r.activeText(r.symbols.Prompt)+" "+text, width) + "\n"
}

func (r Renderer) Active(spinnerFrame string, event *scenario.Event, streamed string, width int) string {
	if r.ascii {
		spinnerFrame = "*"
	}
	label := "Working"
	if event != nil {
		label = r.eventSummary(*event)
		if event.Type == scenario.EventAssistantChunk {
			label = streamed
		}
	}
	if label == "" {
		label = "Working"
	}
	return r.wrap(r.activeText(spinnerFrame)+" "+label, width)
}

func (r Renderer) IdleHint() string {
	return "Enter to submit" + r.symbols.Separator + "/help for commands"
}

func (r Renderer) Event(event scenario.Event, width int) string {
	switch event.Type {
	case scenario.EventAssistantStart, scenario.EventAssistantChunk:
		return r.wrap(event.Text, width) + "\n"
	case scenario.EventThinking:
		return r.wrap(r.mutedText(r.symbols.Bullet+" "+event.Text), width) + "\n"
	case scenario.EventToolStart:
		return r.tool(event, width)
	case scenario.EventToolOutput:
		return r.wrap("  "+r.mutedText(r.symbols.Branch)+" "+event.Text, width) + "\n"
	case scenario.EventDiff:
		return r.diff(event, width)
	case scenario.EventApproval:
		return r.wrap(r.warningText("? "+event.Text), width) + "\n"
	case scenario.EventNotice:
		return r.wrap(r.mutedText(event.Text), width) + "\n"
	case scenario.EventComplete:
		return r.wrap(r.successText(r.symbols.Success+" "+event.Text), width) + "\n"
	case scenario.EventFail:
		return r.wrap(r.failureText(r.symbols.Failure+" "+event.Text), width) + "\n"
	case scenario.EventPause:
		if event.Text == "" {
			return ""
		}
		return r.wrap(r.mutedText(event.Text), width) + "\n"
	default:
		return ""
	}
}

func (r Renderer) Interrupted() string {
	return r.warningText(r.symbols.Interrupt+" Task interrupted") + "\n"
}

func (r Renderer) Notice(text string, width int) string {
	return r.wrap(r.mutedText(text), width) + "\n"
}

func (r Renderer) Error(text string, width int) string {
	return r.wrap(r.failureText(r.symbols.Failure+" "+text), width) + "\n"
}

func (r Renderer) Help(width int) string {
	text := strings.Join([]string{
		"Commands",
		"  /help                 Show this help",
		"  /clear                Clear the terminal",
		"  /scenario [name]      Show or select a scenario",
		"  /speed [number]       Show or change playback speed",
		"  /loop [on|off]        Show or change continuous replay",
		"  /status                Show current settings",
		"  /quit                  Exit",
		"",
		"Keys: Esc interrupts, Ctrl+C interrupts or exits, Up/Down browse history",
	}, "\n")
	return r.wrap(text, width) + "\n"
}

func (r Renderer) eventSummary(event scenario.Event) string {
	if event.Type == scenario.EventToolStart && event.Tool != nil {
		if event.Tool.Summary != "" {
			return event.Tool.Summary
		}
		return event.Tool.Name
	}
	if event.Type == scenario.EventDiff && event.Diff != nil {
		return "Editing " + event.Diff.Path
	}
	if event.Text != "" {
		return event.Text
	}
	return string(event.Type)
}

func (r Renderer) tool(event scenario.Event, width int) string {
	if event.Tool == nil {
		return ""
	}
	summary := event.Tool.Summary
	if summary == "" {
		summary = event.Tool.Name
	}
	var lines []string
	lines = append(lines, r.wrap(r.symbols.Bullet+" "+summary, width))
	if event.Tool.Command != "" {
		lines = append(lines, r.wrap("  "+r.mutedText(r.symbols.Branch)+" "+r.mutedText(event.Tool.Command), width))
	}
	return strings.Join(lines, "\n") + "\n"
}

func (r Renderer) diff(event scenario.Event, width int) string {
	if event.Diff == nil {
		return ""
	}
	lines := []string{r.wrap(r.symbols.Bullet+" Edited "+event.Diff.Path, width)}
	showNumbers := width >= 60
	lineNumber := event.Diff.OldStart
	for _, line := range event.Diff.Lines {
		prefix := "  "
		if showNumbers && lineNumber > 0 {
			prefix = fmt.Sprintf("%4d ", lineNumber)
		}
		styled := line
		if strings.HasPrefix(line, "+") {
			styled = r.addedText(line)
			lineNumber++
		} else if strings.HasPrefix(line, "-") {
			styled = r.removedText(line)
		} else {
			lineNumber++
		}
		lines = append(lines, r.wrap(prefix+styled, width))
	}
	return strings.Join(lines, "\n") + "\n"
}

func (r Renderer) wrap(text string, width int) string {
	if width <= 0 {
		width = 80
	}
	width = max(20, width-1)
	return lipgloss.Wrap(text, width, "")
}

func (r Renderer) mutedText(value string) string   { return r.style(r.muted, value) }
func (r Renderer) activeText(value string) string  { return r.style(r.active, value) }
func (r Renderer) successText(value string) string { return r.style(r.success, value) }
func (r Renderer) warningText(value string) string { return r.style(r.warning, value) }
func (r Renderer) failureText(value string) string { return r.style(r.failure, value) }
func (r Renderer) addedText(value string) string   { return r.style(r.added, value) }
func (r Renderer) removedText(value string) string { return r.style(r.removed, value) }
func (r Renderer) boldText(value string) string    { return r.style(r.bold, value) }

func (r Renderer) style(style lipgloss.Style, value string) string {
	if r.noColor {
		return value
	}
	return style.Render(value)
}
