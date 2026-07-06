package app

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"

	"charm.land/bubbles/v2/spinner"
	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"

	"fakecodex/internal/scenario"
	"fakecodex/internal/simulation"
	"fakecodex/internal/ui"
)

type State int

const (
	StateIdle State = iota
	StateRunning
	StateCancelling
	StateCompleted
	StateFailed
)

type Config struct {
	Store        *scenario.Store
	Renderer     ui.Renderer
	Version      string
	WorkingDir   string
	ScenarioName string
	Speed        float64
	Seed         uint64
	Loop         bool
}

type eventStartMsg struct {
	generation uint64
	event      scenario.Event
}

type eventDoneMsg struct {
	generation uint64
}

type streamTickMsg struct {
	generation uint64
}

type autoStartMsg struct{}

type loopRestartMsg struct {
	generation uint64
}

type Model struct {
	store      *scenario.Store
	renderer   ui.Renderer
	version    string
	workingDir string

	input   textinput.Model
	initCmd tea.Cmd
	spinner spinner.Model
	width   int

	state          State
	engine         simulation.Engine
	active         *scenario.Event
	streamRunes    []rune
	streamPosition int
	generation     uint64

	history      []string
	historyIndex int
	historyDraft string

	forcedScenario string
	speed          float64
	seed           uint64
	loop           bool
	iteration      int
	current        *scenario.Scenario
}

func New(config Config) Model {
	input := textinput.New()
	input.Prompt = config.Renderer.Prompt()
	input.Placeholder = "Describe a coding task"
	input.CharLimit = 16 << 10
	input.SetWidth(76)
	initCmd := input.Focus()

	spin := spinner.New(spinner.WithSpinner(spinner.Dot))
	if config.Speed <= 0 || math.IsNaN(config.Speed) || math.IsInf(config.Speed, 0) {
		config.Speed = 1
	}
	return Model{
		store:          config.Store,
		renderer:       config.Renderer,
		version:        config.Version,
		workingDir:     config.WorkingDir,
		input:          input,
		initCmd:        initCmd,
		spinner:        spin,
		width:          80,
		state:          StateIdle,
		historyIndex:   -1,
		forcedScenario: config.ScenarioName,
		speed:          config.Speed,
		seed:           config.Seed,
		loop:           config.Loop,
		iteration:      1,
	}
}

func (m Model) Init() tea.Cmd {
	commands := []tea.Cmd{
		m.initCmd,
		tea.Println(m.renderer.Header(m.version, m.workingDir, m.width)),
	}
	if m.forcedScenario != "" {
		commands = append(commands, func() tea.Msg { return autoStartMsg{} })
	}
	return tea.Sequence(commands...)
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case autoStartMsg:
		if m.state != StateIdle || m.forcedScenario == "" {
			return m, nil
		}
		m.input.SetValue("[scenario: " + m.forcedScenario + "]")
		return m.submit()

	case loopRestartMsg:
		if msg.generation != m.generation || m.state != StateRunning || m.current == nil {
			return m, nil
		}
		m.engine = simulation.New(m.current, m.speed, m.generation, m.seed+uint64(m.iteration-1))
		return m, m.nextCmd()

	case tea.WindowSizeMsg:
		m.width = max(20, msg.Width)
		m.input.SetWidth(max(10, m.width-3))
		return m, nil

	case tea.KeyPressMsg:
		key := msg.String()
		if key == "ctrl+c" {
			if m.loop && (m.state == StateRunning || m.state == StateCancelling) {
				return m, tea.Quit
			}
			if m.state == StateRunning || m.state == StateCancelling {
				return m.interrupt()
			}
			return m, tea.Quit
		}
		if key == "esc" && m.state == StateRunning {
			return m.interrupt()
		}
		if key == "ctrl+l" {
			return m, tea.Batch(tea.ClearScreen, tea.Println(m.renderer.Header(m.version, m.workingDir, m.width)))
		}
		if m.state == StateIdle {
			switch key {
			case "enter":
				return m.submit()
			case "up":
				m.historyUp()
				return m, nil
			case "down":
				m.historyDown()
				return m, nil
			}
		}

	case eventStartMsg:
		if msg.generation != m.generation || m.state != StateRunning {
			return m, nil
		}
		m.active = &msg.event
		if msg.event.Type == scenario.EventAssistantChunk {
			m.streamRunes = []rune(msg.event.Text)
			m.streamPosition = 0
			return m, tea.Batch(m.spinner.Tick, m.streamCmd())
		}
		return m, tea.Batch(m.spinner.Tick, m.doneCmd())

	case streamTickMsg:
		if msg.generation != m.generation || m.state != StateRunning || m.active == nil {
			return m, nil
		}
		m.streamPosition = min(len(m.streamRunes), m.streamPosition+2)
		if m.streamPosition < len(m.streamRunes) {
			return m, m.streamCmd()
		}
		return m, m.doneCmd()

	case eventDoneMsg:
		if msg.generation != m.generation || m.state != StateRunning || m.active == nil {
			return m, nil
		}
		return m.finishActive()

	case spinner.TickMsg:
		if m.state == StateRunning {
			var cmd tea.Cmd
			m.spinner, cmd = m.spinner.Update(msg)
			return m, cmd
		}
	}

	if m.state == StateIdle {
		var cmd tea.Cmd
		m.input, cmd = m.input.Update(msg)
		return m, cmd
	}
	return m, nil
}

func (m Model) View() tea.View {
	var builder strings.Builder
	if m.state == StateRunning {
		streamed := ""
		if len(m.streamRunes) > 0 {
			streamed = string(m.streamRunes[:m.streamPosition])
		}
		builder.WriteString(m.renderer.Active(m.spinner.View(), m.active, streamed, m.width))
		builder.WriteString("\n")
		builder.WriteString(m.renderer.Notice("Esc to interrupt", m.width))
	} else {
		builder.WriteString(m.input.View())
		builder.WriteString("\n")
		builder.WriteString(m.renderer.Notice(m.renderer.IdleHint(), m.width))
	}
	return tea.NewView(builder.String())
}

func (m Model) submit() (tea.Model, tea.Cmd) {
	value := strings.TrimSpace(m.input.Value())
	if value == "" {
		return m, nil
	}
	if strings.HasPrefix(value, "/") {
		m.input.SetValue("")
		m.historyIndex = -1
		return m.handleSlash(value)
	}

	selected, err := m.selectScenario(value)
	if err != nil {
		m.input.SetValue("")
		return m, tea.Println(m.renderer.Error(err.Error(), m.width))
	}

	m.history = append(m.history, value)
	m.historyIndex = -1
	m.historyDraft = ""
	m.input.SetValue("")
	m.input.Blur()
	m.generation++
	m.engine = simulation.New(selected, m.speed, m.generation, m.seed)
	m.current = selected
	m.iteration = 1
	m.state = StateRunning
	m.active = nil
	m.streamRunes = nil
	m.streamPosition = 0

	return m, tea.Batch(
		tea.Println(m.renderer.User(value, m.width)),
		m.spinner.Tick,
		m.nextCmd(),
	)
}

func (m Model) selectScenario(prompt string) (*scenario.Scenario, error) {
	if m.forcedScenario != "" {
		return m.store.Load(m.forcedScenario)
	}
	return m.store.Route(prompt)
}

func (m *Model) nextCmd() tea.Cmd {
	event, ok := m.engine.Next()
	if !ok {
		generation := m.generation
		return func() tea.Msg { return eventDoneMsg{generation: generation} }
	}
	generation := m.generation
	delay := m.engine.Delay(event)
	return tea.Tick(delay, func(time.Time) tea.Msg {
		return eventStartMsg{generation: generation, event: event}
	})
}

func (m Model) doneCmd() tea.Cmd {
	generation := m.generation
	duration := m.engine.Duration(*m.active)
	return tea.Tick(duration, func(time.Time) tea.Msg {
		return eventDoneMsg{generation: generation}
	})
}

func (m Model) streamCmd() tea.Cmd {
	generation := m.generation
	delay := m.engine.StreamDelay()
	return tea.Tick(delay, func(time.Time) tea.Msg {
		return streamTickMsg{generation: generation}
	})
}

func (m Model) finishActive() (tea.Model, tea.Cmd) {
	event := *m.active
	block := m.renderer.Event(event, m.width)
	m.active = nil
	m.streamRunes = nil
	m.streamPosition = 0

	switch event.Type {
	case scenario.EventComplete:
		if m.loop {
			return m.restartLoop(block)
		}
		m.state = StateCompleted
		m.state = StateIdle
		return m, tea.Batch(tea.Println(block), m.input.Focus())
	case scenario.EventFail:
		if m.loop {
			return m.restartLoop(block)
		}
		m.state = StateFailed
		m.state = StateIdle
		return m, tea.Batch(tea.Println(block), m.input.Focus())
	default:
		return m, tea.Batch(tea.Println(block), m.nextCmd())
	}
}

func (m Model) restartLoop(block string) (tea.Model, tea.Cmd) {
	m.generation++
	m.iteration++
	m.state = StateRunning
	generation := m.generation
	restart := tea.Tick(m.engine.LoopDelay(), func(time.Time) tea.Msg {
		return loopRestartMsg{generation: generation}
	})
	return m, tea.Batch(tea.Println(block), restart)
}

func (m Model) interrupt() (tea.Model, tea.Cmd) {
	m.state = StateCancelling
	m.generation++
	m.active = nil
	m.streamRunes = nil
	m.streamPosition = 0
	m.current = nil
	m.state = StateIdle
	return m, tea.Batch(tea.Println(m.renderer.Interrupted()), m.input.Focus())
}

func (m Model) handleSlash(value string) (tea.Model, tea.Cmd) {
	fields := strings.Fields(value)
	command := strings.ToLower(fields[0])
	printUser := tea.Println(m.renderer.User(value, m.width))

	switch command {
	case "/help":
		return m, tea.Batch(printUser, tea.Println(m.renderer.Help(m.width)))
	case "/clear":
		return m, tea.Batch(tea.ClearScreen, tea.Println(m.renderer.Header(m.version, m.workingDir, m.width)))
	case "/quit", "/exit":
		return m, tea.Quit
	case "/status":
		scenarioName := m.forcedScenario
		if scenarioName == "" {
			scenarioName = "auto"
		}
		status := fmt.Sprintf("scenario: %s  speed: %.2fx  seed: %d  loop: %t", scenarioName, m.speed, m.seed, m.loop)
		return m, tea.Batch(printUser, tea.Println(m.renderer.Notice(status, m.width)))
	case "/scenario":
		if len(fields) == 1 {
			current := m.forcedScenario
			if current == "" {
				current = "auto"
			}
			return m, tea.Batch(printUser, tea.Println(m.renderer.Notice("current scenario: "+current, m.width)))
		}
		name := fields[1]
		if name == "auto" {
			m.forcedScenario = ""
			return m, tea.Batch(printUser, tea.Println(m.renderer.Notice("scenario routing set to auto", m.width)))
		}
		if _, err := m.store.Load(name); err != nil {
			return m, tea.Batch(printUser, tea.Println(m.renderer.Error(err.Error(), m.width)))
		}
		m.forcedScenario = name
		return m, tea.Batch(printUser, tea.Println(m.renderer.Notice("scenario set to "+name, m.width)))
	case "/speed":
		if len(fields) == 1 {
			return m, tea.Batch(printUser, tea.Println(m.renderer.Notice(fmt.Sprintf("speed: %.2fx", m.speed), m.width)))
		}
		speed, err := strconv.ParseFloat(fields[1], 64)
		if err != nil || speed <= 0 || math.IsNaN(speed) || math.IsInf(speed, 0) {
			return m, tea.Batch(printUser, tea.Println(m.renderer.Error("speed must be a positive number", m.width)))
		}
		m.speed = speed
		return m, tea.Batch(printUser, tea.Println(m.renderer.Notice(fmt.Sprintf("speed set to %.2fx", m.speed), m.width)))
	case "/loop":
		if len(fields) == 1 {
			return m, tea.Batch(printUser, tea.Println(m.renderer.Notice(fmt.Sprintf("loop: %t", m.loop), m.width)))
		}
		switch strings.ToLower(fields[1]) {
		case "on", "true", "1":
			m.loop = true
		case "off", "false", "0":
			m.loop = false
		default:
			return m, tea.Batch(printUser, tea.Println(m.renderer.Error("loop must be on or off", m.width)))
		}
		return m, tea.Batch(printUser, tea.Println(m.renderer.Notice(fmt.Sprintf("loop set to %t", m.loop), m.width)))
	default:
		return m, tea.Batch(printUser, tea.Println(m.renderer.Error("unknown command; use /help", m.width)))
	}
}

func (m *Model) historyUp() {
	if len(m.history) == 0 {
		return
	}
	if m.historyIndex == -1 {
		m.historyDraft = m.input.Value()
		m.historyIndex = len(m.history) - 1
	} else if m.historyIndex > 0 {
		m.historyIndex--
	}
	m.input.SetValue(m.history[m.historyIndex])
}

func (m *Model) historyDown() {
	if m.historyIndex == -1 {
		return
	}
	if m.historyIndex < len(m.history)-1 {
		m.historyIndex++
		m.input.SetValue(m.history[m.historyIndex])
		return
	}
	m.historyIndex = -1
	m.input.SetValue(m.historyDraft)
}
