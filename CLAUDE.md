# CLAUDE.md

Guidance for Claude Code when working with this repository.

## Project Overview

ConsoleDeck is a cross-platform macro deck with Arduino hardware integration. It consists of:
- **Python serial listener** - Headless daemon that executes button actions
- **Go TUI** - Terminal interface for configuring buttons (`consoledeck-cli/`)

## Commands

```bash
# Run serial listener (production)
python main.py

# Configure buttons via TUI
cd consoledeck-cli && go build -o deck && ./deck

# Python dependencies
pip install pyserial pynput

# Go dependencies (handled by go.mod)
cd consoledeck-cli && go mod download
```

## Architecture

- `main.py` - Entry point, loads config, starts serial listener loop
- `logic.py` - Serial communication, action execution (link/exe), media key simulation via pynput
- `consoledeck-cli/` - Go TUI using BubbleTea framework
  - `config/config.go` - Config loading/saving
  - `tui/model.go` - State machine
  - `tui/views.go` - Render logic
- `arduino_worker/arduino_worker.ino` - Hardware firmware

## Arduino Protocol (9600 baud)

- Buttons: `BUTTON_1` through `BUTTON_9`, `MEDIA`
- Encoder: `VOLUME_{N}` (absolute counter), `MUTE`

## Config Format (config.json)

```json
{
  "BUTTON_1": { "type": "link", "value": "https://example.com" },
  "BUTTON_2": { "type": "exe", "value": "/path/to/app" },
  "BUTTON_3": { "type": "none", "value": "" }
}
```

## Platform Notes

Cross-platform: Uses `pynput` for media keys, auto-detects Arduino on Windows (COM*) and Linux (ttyACM*/ttyUSB*).
