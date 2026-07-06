package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"math"
	"os"
	"strings"

	tea "charm.land/bubbletea/v2"

	"fakecodex/internal/app"
	"fakecodex/internal/platform"
	"fakecodex/internal/scenario"
	"fakecodex/internal/ui"
	"fakecodex/scenarios"
)

var (
	version = "dev"
	commit  = "none"
	builtAt = "unknown"
)

type options struct {
	scenario string
	speed    float64
	seed     uint64
	list     bool
	loop     bool
	noColor  bool
	ascii    bool
	version  bool
}

func main() {
	if err := run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr); err != nil {
		fmt.Fprintln(os.Stderr, "fakecodex:", err)
		os.Exit(1)
	}
}

func run(args []string, stdin *os.File, stdout, stderr io.Writer) error {
	options, err := parseFlags(args, stderr)
	if err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}
	if options.version {
		_, err := fmt.Fprintf(stdout, "fakecodex %s (commit %s, built %s)\n", version, commit, builtAt)
		return err
	}

	store := scenario.NewStore(scenarios.Builtins)
	if options.list {
		return printScenarios(stdout, store)
	}
	if options.scenario != "" {
		if _, err := store.Load(options.scenario); err != nil {
			return err
		}
	}

	workdir, _ := os.Getwd()
	interactive := platform.IsTerminal(stdin) && writerIsTerminal(stdout)
	noColor := platform.NoColor(options.noColor) || !interactive
	renderer := ui.NewRenderer(noColor, options.ascii)

	if !interactive {
		prompt, err := io.ReadAll(io.LimitReader(stdin, 64<<10))
		if err != nil {
			return fmt.Errorf("read prompt: %w", err)
		}
		return app.RunPlain(stdout, app.PlainConfig{
			Store: store, Renderer: renderer, Version: version, WorkingDir: workdir,
			ScenarioName: options.scenario, Prompt: string(prompt), Loop: options.loop, Speed: options.speed, Seed: options.seed,
		})
	}

	model := app.New(app.Config{
		Store: store, Renderer: renderer, Version: version, WorkingDir: workdir,
		ScenarioName: options.scenario, Speed: options.speed, Seed: options.seed, Loop: options.loop,
	})
	program := tea.NewProgram(model)
	_, err = program.Run()
	if err != nil {
		return fmt.Errorf("run terminal interface: %w", err)
	}
	return nil
}

func parseFlags(args []string, output io.Writer) (options, error) {
	var value options
	var once bool
	set := flag.NewFlagSet("fakecodex", flag.ContinueOnError)
	set.SetOutput(output)
	set.StringVar(&value.scenario, "scenario", "", "use an embedded scenario name or local JSON path")
	set.Float64Var(&value.speed, "speed", 1, "playback speed multiplier")
	set.Uint64Var(&value.seed, "seed", 1, "seed for reproducible simulation")
	set.BoolVar(&value.list, "list", false, "list embedded scenarios and exit")
	set.BoolVar(&value.loop, "loop", true, "replay the selected scenario until interrupted")
	set.BoolVar(&once, "once", false, "run the selected scenario once")
	set.BoolVar(&value.noColor, "no-color", false, "disable terminal colors")
	set.BoolVar(&value.ascii, "ascii", false, "use ASCII-only symbols")
	set.BoolVar(&value.version, "version", false, "show version information")
	set.Usage = func() {
		fmt.Fprintln(output, "Usage: fakecodex [flags]")
		fmt.Fprintln(output)
		fmt.Fprintln(output, "Offline terminal simulation of a coding agent. No login or API key required.")
		fmt.Fprintln(output)
		set.PrintDefaults()
	}
	if err := set.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return value, err
		}
		return value, err
	}
	if set.NArg() != 0 {
		return value, fmt.Errorf("unexpected positional arguments: %s", strings.Join(set.Args(), " "))
	}
	if value.speed <= 0 || math.IsNaN(value.speed) || math.IsInf(value.speed, 0) {
		return value, errors.New("--speed must be a positive finite number")
	}
	if once {
		value.loop = false
	}
	return value, nil
}

func printScenarios(writer io.Writer, store *scenario.Store) error {
	items, err := store.List()
	if err != nil {
		return err
	}
	for _, item := range items {
		if _, err := fmt.Fprintf(writer, "%-16s %s\n", item.Name, item.Title); err != nil {
			return err
		}
	}
	return nil
}

func writerIsTerminal(writer io.Writer) bool {
	file, ok := writer.(*os.File)
	return ok && platform.IsTerminal(file)
}
