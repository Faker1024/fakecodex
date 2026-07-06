# FakeCodex

FakeCodex is a lightweight, fully offline terminal simulator for coding-agent demos. It recreates the visual rhythm of an AI coding session with streamed responses, tool calls, file diffs, test output, and completion states, without connecting to a model or touching your project.

No account, login, API key, or network connection is required.

> [!IMPORTANT]
> FakeCodex is an independent simulation tool. It is not an OpenAI product and is not affiliated with OpenAI. The interface displays a `SIMULATION` label to make this distinction clear.

## Features

- Native terminal UI built with Go and Bubble Tea
- Streamed assistant-style output and animated activity states
- Simulated file reads, searches, shell commands, diffs, and test results
- Built-in scenarios with keyword-based routing
- Continuous playback by default
- Varied text, tools, files, and diffs between passes
- Custom JSON scenarios
- Reproducible output variation with `--seed`
- Randomized pauses between steps, streamed chunks, and continuous passes
- Responsive terminal layout
- Colorless and ASCII-only modes
- Sequential output when stdout is redirected
- Single executable with no runtime dependency

FakeCodex never executes the commands shown on screen. It does not modify project files, invoke Git, call remote APIs, or start subprocesses.

## Requirements

- Go 1.25 or newer when building from source
- A modern terminal for interactive mode

## Build

### macOS and Linux

```bash
go build -o fakecodex ./cmd/fakecodex
./fakecodex
```

### Windows

```powershell
go build -o fakecodex.exe ./cmd/fakecodex
./fakecodex.exe
```

## Quick Start

Start the interactive terminal:

```bash
fakecodex
```

Run a built-in scenario immediately:

```bash
fakecodex --scenario fix-login
```

Playback continues indefinitely by default. Each pass rotates through alternative messages, tool summaries, test output, and diffs without displaying loop counters or restart notices.

The default pace is intentionally unhurried. Step pauses, delays between streamed chunks, and the gap between passes vary naturally. Use `--speed` to adjust the overall timing while keeping the variation.

Press `Ctrl+C` to exit. Use `--once` to play a single pass:

```bash
fakecodex --scenario build-feature --once
```

More examples:

```bash
fakecodex --scenario build-feature --speed 2
fakecodex --scenario test-failure --ascii --no-color
fakecodex --scenario fix-login --seed 42
fakecodex --list
```

## Command-Line Options

```text
--scenario <name|path>  Use a built-in scenario or a local JSON file
--speed <number>        Set the playback speed multiplier (default: 1.0)
--seed <number>         Set the reproducible variation seed
--list                  List built-in scenarios and exit
--loop                  Replay continuously (enabled by default)
--once                  Play one pass and stop
--no-color              Disable terminal colors
--ascii                 Use ASCII-only symbols
--version               Print version information
--help                  Show command help
```

## Interactive Commands

```text
/help
/clear
/scenario [name|auto]
/speed [number]
/loop [on|off]
/status
/quit
```

Keyboard controls:

- `Enter`: submit a prompt
- `Up` / `Down`: browse input history
- `Esc`: stop the current simulation and return to the prompt
- `Ctrl+C`: exit during continuous playback; otherwise interrupt or exit
- `Ctrl+L`: clear the terminal

## Redirected Output

When stdin or stdout is redirected, FakeCodex uses sequential text output instead of the interactive renderer.

Use `--once` when writing to a file so the command terminates:

```bash
fakecodex --scenario fix-login --once > transcript.txt
```

Prompts can also be piped into the scenario router:

```bash
echo "Fix the login token validation" | fakecodex --once
```

## Built-In Scenarios

```bash
fakecodex --list
```

The current built-in scenarios are:

- `fix-login`: traces and fixes a simulated authentication regression
- `build-feature`: demonstrates a focused feature implementation
- `test-failure`: demonstrates a task blocked by missing test data
- `general`: fallback workflow for unmatched prompts

## Custom Scenarios

Pass a JSON file to `--scenario`:

```bash
fakecodex --scenario path/to/demo.json
```

Paths and commands inside a scenario are display-only strings. FakeCodex does not read those paths or execute those commands.

```json
{
  "schema_version": 1,
  "name": "demo",
  "title": "Demo task",
  "match": ["demo"],
  "events": [
    {
      "type": "thinking",
      "text": "Inspecting the project",
      "text_variants": [
        "Tracing the relevant code path",
        "Reviewing the surrounding implementation"
      ],
      "duration_ms": 500
    },
    {
      "type": "tool_start",
      "tool": {
        "name": "shell_command",
        "summary": "Run tests",
        "summary_variants": [
          "Run the focused test suite",
          "Verify the updated behavior"
        ],
        "command": "go test ./..."
      },
      "duration_ms": 700
    },
    {
      "type": "tool_output",
      "text": "All tests passed"
    },
    {
      "type": "complete",
      "text": "Task completed"
    }
  ]
}
```

Supported event types:

```text
assistant_start  assistant_chunk  thinking  tool_start  tool_output
diff             approval         notice    pause       complete    fail
```

Use `text_variants` for alternative event copy, `summary_variants` for tool summaries, and `variants` for alternative diff payloads. Continuous playback rotates these values deterministically.

Scenario files are validated before playback. File size, event count, duration, and text length are bounded.

## Safety Model

FakeCodex is intentionally a visual simulator, not an autonomous agent:

- no model or API integration
- no network requests
- no shell execution
- no file writes
- no Git operations
- no authentication or credential storage

The only optional project-side read is the explicitly supplied JSON scenario file.

## Development

```bash
go fmt ./...
go vet ./...
go test ./...
go build ./cmd/fakecodex
```

Release archives for Windows, macOS, and Linux are configured through GoReleaser. GitHub Actions runs tests and builds on all three operating systems.

See [DESIGN.md](DESIGN.md) for the architecture and [EXECUTION.md](EXECUTION.md) for the implementation plan.

## License

[MIT](LICENSE)
