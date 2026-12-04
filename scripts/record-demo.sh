#!/usr/bin/env bash
set -euo pipefail

cd "$(dirname "$0")/.."
for cmd in vhs ttyd ffmpeg tmux mux; do
    command -v "$cmd" >/dev/null || { printf 'Missing command: %s\n' "$cmd" >&2; exit 1; }
done
tmux list-sessions >/dev/null

state_dir=$(mktemp -d)
trap 'rm -r "$state_dir"' EXIT
export XDG_STATE_HOME="$state_dir"
unset NO_COLOR
export COLORTERM=truecolor
vhs demo.tape
