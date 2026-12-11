#!/bin/sh
# Run from course/ai-engineer. Keep the active release in an isolated directory.
set -eu
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
go build -o "$work/archive" .
for version in v1 v2; do
    mkdir "$work/$version"
    cp archive.json "$work/$version/archive.json"
done
printf '%s\n' 1 > "$work/v1/min-score"
printf '%s\n' 3 > "$work/v2/min-score"
activate() {
    printf '%s\n' "$1" > "$work/next"
    mv "$work/next" "$work/active"
}
report() {
    version=$(cat "$work/active")
    folder="$work/$version"
    for lang in ru kz en; do
        "$work/archive" -data "$folder/archive.json" -min-score "$(cat "$folder/min-score")" \
            -lang "$lang" eval "lab/release/$lang.tsv" > "$work/report"
        printf '%s %s\n' "$version" "$lang"
        tail -2 "$work/report"
        grep -Fxq 'correct sources: 2/2' "$work/report" || return 1
        grep -Fxq 'correct refusals: 1/1' "$work/report" || return 1
    done
}
activate v1
report
activate v2
if report; then
    echo 'The deliberately broken candidate unexpectedly passed.' >&2
    exit 1
fi
activate v1
report
echo 'restored=v1'
