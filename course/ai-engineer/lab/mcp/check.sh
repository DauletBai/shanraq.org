#!/bin/sh
# Run from lab/mcp; each request uses an independent client and server process.
set -eu
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
go build -o "$work/archive" .
client="$work/archive"

"$client" caps | grep -E '^protocol=.+ resources=true tools=true$'
test "$("$client" list)" = 'archive://games/game-9'
test "$("$client" search nine)" = '{"uris":["archive://games/game-9"]}'
test "$("$client" search twelve)" = '{"uris":[]}'
expect_failure() {
    if "$@" > "$work/stdout" 2> "$work/error"; then
        return 1
    fi
    test -s "$work/error"
}
expect_failure "$client" search ''
expect_failure "$client" -timeout 20ms search nine
grep -i 'deadline' "$work/error"
test "$("$client" -role reader search six)" = '{"uris":[]}'
expect_failure "$client" -role reader read archive://games/game-6
test "$("$client" -role editor search six)" = '{"uris":["archive://games/game-6"]}'
"$client" -role editor read archive://games/game-6 | grep -F 'Qxc4'
for role in reader editor; do
    "$client" -role "$role" read archive://games/game-9 | grep -F 'draw'
done
