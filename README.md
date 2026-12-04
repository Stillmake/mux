# mux

English | [한국어](README.ko.md) | [简体中文](README.zh-CN.md)

**A TUI for managing tmux sessions, with live previews and AI agent detection.**

![Demo](assets/demo.gif)

## Installation

```bash
# Choose one installation method
curl -sSL https://raw.githubusercontent.com/Stillmake/mux/main/install.sh | bash
# or
brew install stillmake/tap/mux
# or
go install github.com/Stillmake/mux/cmd/mux@latest
```

## The Problem

In the age of AI-powered development, a typical workflow looks like:

- **Session 1**: Claude Code working on your feature
- **Session 2**: Codex reviewing your test suite
- **Session 3**: Dev server running your app
- **Session 4**: Another Claude session refactoring a different module

tmux's built-in `choose-session` shows you a list of names — but which session has Claude waiting for your input? Which one is still running? You end up cycling through sessions blindly.

- Preview session output before switching.
- Detect Claude, Codex, Gemini, and other AI agents.
- Show Git branches and distinguish worktrees.
- Track Claude Code token usage and estimated cost.
- Open mux as a tmux popup.
- Navigate and filter with the keyboard; sort, resize, and close sessions with the keyboard or mouse.

## Usage

Run `mux` to open the session manager. To open it as a tmux popup, set up a keybinding and reload the config:

```bash
mux setup-keybind              # prefix + m
tmux source-file ~/.tmux.conf
```

Use `mux popup` to open the popup directly. Popup mode requires tmux 3.2+.

To show AI agents in the tmux status bar, add this to `~/.tmux.conf`:

```tmux
set -g status-right '#(mux status)'
```

### Keybindings

| Key | Action |
|---|---|
| `j` / `k` | Move down / up |
| `g` / `G` | Jump to first / last |
| `Enter` | Attach to selected session |
| `n` | Create new session |
| `r` | Rename session |
| `x` | Delete session (with confirmation) |
| `/` | Filter sessions by name or path |
| `s` / click `Sort` | Cycle sort order (Name / Activity / Created ↑ / Created ↓) |
| `-` / `+` | Decrease / increase the session list width |
| `Esc` | Clear filter / cancel |
| `q` | Quit |

The selected sort order and panel split are saved in `$XDG_STATE_HOME/mux/state.stillmake.json` (default: `~/.local/state/mux/state.stillmake.json`).

## Requirements

- tmux (popup mode requires 3.2+)
- Linux or macOS

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md) for guidelines.

To regenerate the demo GIF and screenshot from your current tmux sessions, install VHS, ttyd, ffmpeg, and Chrome or Chromium, then run `scripts/record-demo.sh`. The recording may include session names, paths, and terminal output. It uses a temporary state directory so it does not change your saved sort or split settings.

## License

[MIT](LICENSE)

## Releases

Run `scripts/release.sh vMAJOR.MINOR.PATCH` on macOS to sign and notarize the macOS binaries, publish the release, and update `stillmake/homebrew-tap`. The script uses the `sm` asc profile (override with `ASC_PROFILE`) and a Developer ID Application signing identity.
