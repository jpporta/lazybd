#!/usr/bin/env bash
# Show what lazybd puts on screen, without an interactive terminal.
# Builds lazybd, runs it in a detached tmux session, then prints the screen
# after launch and after each key.
#
#   scripts/screen.sh [-C DIR] [-s COLSxROWS] [KEY...]
#
#   -C DIR   run lazybd in DIR (default: the current directory)
#   -s WxH   terminal size (default: 100x24)
#   KEY      tmux send-keys names: j, k, Enter, Tab, C-c, ...
#
# Example: scripts/screen.sh -C "$(mktemp -d)" j j q
set -euo pipefail

dir=$PWD
size=100x24
while getopts "C:s:" opt; do
	case $opt in
	C) dir=$OPTARG ;;
	s) size=$OPTARG ;;
	*) exit 2 ;;
	esac
done
shift $((OPTIND - 1))

root=$(git -C "$(dirname "$0")" rev-parse --show-toplevel)
bin=$(mktemp -d)/lazybd
(cd "$root" && go build -o "$bin" .)

session="lazybd-screen-$$"
trap 'tmux kill-session -t "$session" 2>/dev/null || true; rm -rf "$(dirname "$bin")"' EXIT
tmux new-session -d -s "$session" -x "${size%x*}" -y "${size#*x}" -c "$dir" "\"$bin\"; echo \"[lazybd exited: \$?]\"; sleep 3600"

pause() { perl -e 'select(undef, undef, undef, $ARGV[0])' "$1"; }
show() {
	echo "--- $1 ---"
	tmux capture-pane -p -t "$session" | sed -e :a -e '/^\n*$/{$d;N;ba' -e '}'
}

# Wait up to 10s for the first frame, then let the snapshot load settle.
for _ in $(seq 1 40); do
	[ -n "$(tmux capture-pane -p -t "$session" | tr -d '[:space:]')" ] && break
	pause 0.25
done
pause 1
show "launch"

for key in "$@"; do
	tmux send-keys -t "$session" "$key"
	pause 0.5
	show "after $key"
done
