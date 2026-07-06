package app

import (
	"bufio"
	"fmt"
	"io"
	"strings"
	"time"

	"fakecodex/internal/scenario"
	"fakecodex/internal/simulation"
	"fakecodex/internal/ui"
)

type PlainConfig struct {
	Store        *scenario.Store
	Renderer     ui.Renderer
	Version      string
	WorkingDir   string
	ScenarioName string
	Prompt       string
	Loop         bool
	Speed        float64
	Seed         uint64
}

// RunPlain renders deterministic, animation-free output for redirected I/O.
func RunPlain(writer io.Writer, config PlainConfig) error {
	const width = 100
	if _, err := fmt.Fprintln(writer, config.Renderer.Header(config.Version, config.WorkingDir, width)); err != nil {
		return err
	}

	var selected *scenario.Scenario
	var err error
	prompt := strings.TrimSpace(config.Prompt)
	if config.ScenarioName != "" {
		selected, err = config.Store.Load(config.ScenarioName)
		if prompt == "" {
			prompt = "[scenario: " + config.ScenarioName + "]"
		}
	} else if prompt != "" {
		selected, err = config.Store.Route(prompt)
	} else {
		return fmt.Errorf("interactive terminal required; pipe a prompt or use --scenario")
	}
	if err != nil {
		return err
	}

	if _, err := fmt.Fprintln(writer, config.Renderer.User(prompt, width)); err != nil {
		return err
	}
	buffer := bufio.NewWriter(writer)
	iteration := uint64(1)
	for {
		engine := simulation.New(selected, config.Speed, iteration, config.Seed+iteration-1)
		for {
			event, ok := engine.Next()
			if !ok {
				break
			}
			if _, err := buffer.WriteString(config.Renderer.Event(event, width)); err != nil {
				return err
			}
			if err := buffer.Flush(); err != nil {
				return err
			}
			if config.Loop {
				time.Sleep(engine.Duration(event))
			}
		}
		if !config.Loop {
			return buffer.Flush()
		}
		iteration++
		time.Sleep(engine.LoopDelay())
	}
}
