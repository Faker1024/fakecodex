package simulation

import (
	"math"
	"math/rand/v2"
	"time"

	"fakecodex/internal/scenario"
)

const (
	defaultEventDuration = 500 * time.Millisecond
	defaultStreamDelay   = 70 * time.Millisecond
	defaultLoopDelay     = 3 * time.Second
)

// Engine advances a scenario one event at a time.
type Engine struct {
	scenario   *scenario.Scenario
	index      int
	generation uint64
	speed      float64
	random     *rand.Rand
	variant    uint64
	loopWait   time.Duration
}

func New(value *scenario.Scenario, speed float64, generation, seed uint64) Engine {
	if speed <= 0 || math.IsNaN(speed) || math.IsInf(speed, 0) {
		speed = 1
	}
	random := rand.New(rand.NewPCG(seed, seed^0x9e3779b97f4a7c15))
	return Engine{
		scenario: value, speed: speed, generation: generation,
		random:   random,
		variant:  seed,
		loopWait: time.Duration(1800+random.IntN(2701)) * time.Millisecond,
	}
}

func (e *Engine) Next() (scenario.Event, bool) {
	if e.scenario == nil || e.index >= len(e.scenario.Events) {
		return scenario.Event{}, false
	}
	event := e.scenario.Events[e.index]
	e.index++
	if len(event.TextVariants) > 0 {
		event.Text = event.TextVariants[int(e.variant%uint64(len(event.TextVariants)))]
	}
	if event.Tool != nil {
		tool := *event.Tool
		if len(tool.SummaryVariants) > 0 {
			tool.Summary = tool.SummaryVariants[int(e.variant%uint64(len(tool.SummaryVariants)))]
		}
		event.Tool = &tool
	}
	if event.Diff != nil {
		diff := *event.Diff
		if len(diff.Variants) > 0 {
			variant := diff.Variants[int(e.variant%uint64(len(diff.Variants)))]
			diff.Path = variant.Path
			diff.OldStart = variant.OldStart
			diff.Lines = append([]string(nil), variant.Lines...)
		}
		event.Diff = &diff
	}
	// A small deterministic timing variation keeps the simulation natural while
	// preserving exact replay for a given seed.
	if event.DelayMS > 0 {
		event.DelayMS = jitter(event.DelayMS, e.random)
	} else {
		event.DelayMS = randomDelay(event.Type, e.random)
	}
	if event.DurationMS > 0 {
		event.DurationMS = jitter(event.DurationMS, e.random)
	}
	return event, true
}

func (e Engine) Generation() uint64 {
	return e.generation
}

func (e Engine) ScenarioName() string {
	if e.scenario == nil {
		return ""
	}
	return e.scenario.Name
}

func (e Engine) Delay(event scenario.Event) time.Duration {
	return e.scaled(time.Duration(event.DelayMS) * time.Millisecond)
}

func (e Engine) Duration(event scenario.Event) time.Duration {
	duration := time.Duration(event.DurationMS) * time.Millisecond
	if duration == 0 {
		duration = defaultEventDuration
	}
	return e.scaled(duration)
}

func (e Engine) StreamDelay() time.Duration {
	delay := defaultStreamDelay
	if e.random != nil {
		delay = time.Duration(45+e.random.IntN(76)) * time.Millisecond
	}
	return e.scaled(delay)
}

func (e Engine) LoopDelay() time.Duration {
	delay := e.loopWait
	if delay <= 0 {
		delay = defaultLoopDelay
	}
	return e.scaled(delay)
}

func (e Engine) scaled(duration time.Duration) time.Duration {
	result := time.Duration(float64(duration) / e.speed)
	if result < time.Millisecond {
		return time.Millisecond
	}
	return result
}

func jitter(value int, random *rand.Rand) int {
	if random == nil {
		return value
	}
	factor := 0.90 + random.Float64()*0.80
	return max(1, int(math.Round(float64(value)*factor)))
}

func randomDelay(eventType scenario.EventType, random *rand.Rand) int {
	if random == nil {
		return 500
	}
	minMS, maxMS := 350, 1100
	switch eventType {
	case scenario.EventThinking:
		minMS, maxMS = 450, 1300
	case scenario.EventToolStart:
		minMS, maxMS = 650, 1800
	case scenario.EventDiff:
		minMS, maxMS = 800, 1900
	case scenario.EventToolOutput:
		minMS, maxMS = 400, 1100
	case scenario.EventComplete, scenario.EventFail:
		minMS, maxMS = 700, 1600
	case scenario.EventAssistantChunk:
		minMS, maxMS = 500, 1400
	}
	return minMS + random.IntN(maxMS-minMS+1)
}
