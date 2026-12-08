# hue-tui

[![CI](https://github.com/angristan/hue-tui/actions/workflows/ci.yml/badge.svg)](https://github.com/angristan/hue-tui/actions/workflows/ci.yml)
[![Go Version](https://img.shields.io/github/go-mod/go-version/angristan/hue-tui)](https://go.dev/)
[![License](https://img.shields.io/github/license/angristan/hue-tui)](LICENSE)

A terminal-based Philips Hue control application written in Go.

![demo](demo/demo.gif)

## Features

- **Bridge Discovery**: Automatic discovery via mDNS and Philips Hue cloud
- **Bridge Pairing**: Easy link button pairing flow
- **Light Control**: Toggle, brightness, color temperature
- **Room Grouping**: Lights organized by room with group controls
- **Scene Activation**: Browse and activate scenes, including dynamic (animated) recall
- **Automations**: Browse wake-up / sleep / timer automations; toggle, add, edit and delete; rooms show counts
- **Controls Viewer**: Browse tap-switch buttons with last events and bindings (read-only)
- **Zones**: Hue zones as first-class rows with the same controls as rooms
- **Mouse**: click-to-select and wheel-scroll in the list and all modals
- **Real-time Updates**: Server-sent events for live state updates
- **Search**: Filter lights by name
- **Keyboard-driven**: Full vim-style navigation

## Installation

### Homebrew

```bash
brew tap angristan/tap
brew install hue-tui
```

### From releases

Download the latest release from the [releases page](https://github.com/angristan/hue-tui/releases).

### Using Go

```bash
go install github.com/angristan/hue-tui/cmd/hue@latest
```

### From source

```bash
git clone https://github.com/angristan/hue-tui
cd hue-tui
make build
./hue
```

## Usage

```bash
hue
```

On first run, the app will:

1. Search for Hue bridges on your network
2. Prompt you to press the link button on your bridge
3. Save the connection credentials for future use

If no bridges are found, select **Enter IP manually** (or press `m`) and type
the bridge's address.

## Keybindings

### Navigation

| Key            | Action               |
| -------------- | -------------------- |
| `j` / `↓`      | Move down            |
| `k` / `↑`      | Move up              |
| `PgUp` / `PgDn` | Page up / down       |
| `Home` / `End` | Jump to first / last |
| `h` / `←`      | Decrease brightness  |
| `l` / `→`      | Increase brightness  |

### Light Control

| Key       | Action                                            |
| --------- | ------------------------------------------------- |
| `Space`   | Toggle light on/off                               |
| `0`       | Set brightness to 100%                            |
| `1-9`     | Set brightness to 10-90%                          |
| `w`       | Warmer color temperature                          |
| `c`       | Cooler color temperature                          |
| `[` / `]` | Decrease / increase hue (color-capable lights)    |
| `-`       | Decrease saturation (color-capable lights)        |
| `=` / `+` | Increase saturation (color-capable lights)        |

### Room Control

| Key       | Action                           |
| --------- | -------------------------------- |
| `a`       | Turn all lights in room on       |
| `x`       | Turn all lights in room off      |
| `Space`   | Toggle all lights in room on/off |
| `h` / `l` | Dim / brighten all lights in room |

### Other

| Key     | Action            |
| ------- | ----------------- |
| `s`     | Open scenes modal |
| `d`     | Dynamic scene recall (in scenes modal) |
| `t`     | Open automations modal (space toggles on/off) |
| `e`     | Edit automation (in automations modal) |
| `a` `d` | Add / delete automation (in automations modal) |
| `C`     | Open controls modal |
| `/`     | Search lights     |
| `Tab`   | Toggle side panel |
| `r`     | Refresh           |
| `q`     | Quit              |

### Automations Modal

The automations modal (`t`) manages the bridge's automations directly:

| Key     | Action                                                                 |
| ------- | ---------------------------------------------------------------------- |
| `Space` | Toggle the selected automation on/off                                  |
| `e`     | Edit the selected automation (time, days, fade; not switch bindings)   |
| `a`     | Add a new timer (created disabled)                                     |
| `d`     | Delete the selected automation (confirm with `y`, keep with `n`)       |
| `Esc`   | Close                                                                  |

While editing or adding, `Tab` moves between fields, `Enter` saves and `Esc`
cancels. In the days field, `1`-`7` toggle Monday-Sunday, `Space` flips the
day under the cursor, and `p` cycles the Weekdays → Weekends → Daily presets.
Time and fade fields nudge with `↑`/`↓` (±15 minutes / fade presets), so
nothing has to be typed.

## Configuration

Configuration is stored in `~/.config/hue-cli/config.json`:

```json
{
  "bridges": [
    {
      "host": "192.0.2.100",
      "username": "<app-key>",
      "bridge_id": "001788FFFE123456"
    }
  ],
  "last_bridge_id": "001788FFFE123456"
}
```

## Requirements

- Philips Hue Bridge (v2 API)
- Network access to the bridge

## Tech Stack

| Component        | Library                                                  |
| ---------------- | -------------------------------------------------------- |
| TUI Framework    | [Bubble Tea](https://github.com/charmbracelet/bubbletea) |
| Styling          | [Lip Gloss](https://github.com/charmbracelet/lipgloss)   |
| UI Components    | [Bubbles](https://github.com/charmbracelet/bubbles)      |
| mDNS Discovery   | [hashicorp/mdns](https://github.com/hashicorp/mdns)      |
| Real-time Events | Server-sent events over `net/http`                       |

## Project Structure

```
hue-tui/
├── cmd/hue/              Entry point
└── internal/
    ├── api/              Hue Bridge V2 API client
    │   ├── client.go      HTTP client
    │   ├── discovery.go   mDNS + cloud discovery
    │   ├── events.go      Server-sent events
    │   ├── pairing.go     Link button pairing
    │   ├── automations.go Automations API + demo fixtures
    │   ├── controls.go    Tap-switch controls API + demo fixtures
    │   └── demo.go        Simulated bridge for --demo
    ├── config/           Configuration management
    ├── models/           Data models (Light, Room, Scene, Automation, Control, Color)
    └── tui/              Terminal UI
        ├── screens/      Setup, Main, Scenes, Automations, Controls screens
        ├── components/   Reusable UI components
        ├── styles/       Color theme
        └── messages/     Cross-screen messages
```

## Development

```bash
# Build
make build

# Run
make run

# Test
make test

# Lint (requires golangci-lint)
make lint

# Format
make fmt
```

### Demo Mode

Run the full UI against a simulated bridge - no Hue hardware required:

```bash
make demo          # equivalent: ./hue --demo  (or set HUE_DEMO=1)
```

The demo animation at the top of this README is recorded from
`demo/demo.tape` with [VHS](https://github.com/charmbracelet/vhs):

```bash
make vhs           # requires vhs and ffmpeg
```

### Git Hooks

The repository tracks its hooks in `.githooks/`. On development hosts where
the user-wide hook system is installed (git's `core.hooksPath` set globally),
a dispatcher there runs the host-wide privacy and divergence checks first,
then these repo gates: `make check` (fmt-check, vet, race tests, build) at
commit and push time, plus rejection of LLM-ish typography in staged prose
files.

No per-clone installation is needed under that setup - run `make hooks` to
verify the wiring on your clone (host hooks present, no local `core.hooksPath`
override, repo hooks executable). On a host without the user-wide system, the
repo gates can still be enabled manually:
`git config core.hooksPath .githooks` - but prefer the dispatcher setup where
it exists, since a manual override bypasses the host-wide checks. `make
hooks` recognizes that manual state and verifies the repo gates
(reporting host-wide checks absent) instead of failing it. Bypass is
deliberately easy everywhere: `--no-verify`.

### UI Screenshots

`make ui-shots` drives the TUI through its key screens with
[VHS](https://github.com/charmbracelet/vhs) and writes one PNG per screen to
`build/screens/` (git-ignored) - for visual review of layout, colors,
truncation and alignment instead of reading ASCII dumps. Requires `vhs` on
PATH; the recorded GIF in the same directory is a byproduct.

## License

MIT
