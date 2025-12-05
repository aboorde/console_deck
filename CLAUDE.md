# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

ConsoleDeck is a Windows macro deck application with a Pygame GUI for configuring 9 buttons that launch websites or executables. It integrates with Arduino hardware for physical button input and volume control via rotary encoder.

## Commands

```bash
# GUI mode - configure buttons visually
python main.py --gui

# Serial mode - listen for Arduino hardware input (headless)
python main.py

# Install dependencies
pip install pygame pyperclip pyserial
```

## Architecture

**Dual-mode operation:**
- `--gui`: Pygame event loop for visual configuration
- Default: Serial listener waiting for Arduino commands on COM11 at 9600 baud

**Module responsibilities:**
- `main.py` - Entry point, event loop, keyboard/mouse handling
- `gui.py` - Pygame rendering, UI state (button selection, input fields)
- `logic.py` - Config persistence (`config.json`), action execution, serial communication, Windows media key simulation

**Arduino protocol** (`arduino_worker/arduino_worker.ino`):
- Buttons send: `BUTTON_1` through `BUTTON_9`, `MEDIA`
- Encoder sends: `VOLUME_{N}` (absolute counter), `MUTE`

## Platform Notes

Windows-only due to `ctypes.windll.user32` for media key simulation (VK_VOLUME_UP/DOWN, VK_VOLUME_MUTE, VK_MEDIA_PLAY_PAUSE).
