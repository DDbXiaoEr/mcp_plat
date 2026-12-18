#!/bin/sh

SCRIPT_DIR="$(cd "$(dirname "$0")" && pwd)"
BIN_DIR="$SCRIPT_DIR/bin"

cd "$SCRIPT_DIR"

PIDS=""

cleanup() {
    trap - TERM INT
    if [ -n "$PIDS" ]; then
        kill $PIDS 2>/dev/null || true
        wait $PIDS 2>/dev/null || true
    fi
}

trap cleanup TERM INT

for prog in "$BIN_DIR"/*; do
    if [ -x "$prog" ] && [ ! -d "$prog" ]; then
        echo "Starting $(basename "$prog")..."
        "$prog" &
        PIDS="$PIDS $!"
    fi
done

echo "All services started."
wait
