#!/bin/sh
set -eu

action=${1:-}
day=${2:-}

case "$day" in
    ''|*[!0-9]*|???*)
        printf '%s\n' 'Set DAY to a number from 1 to 99, e.g. make new DAY=2.' >&2
        exit 2
        ;;
    0[0-9]) day=${day#0} ;;
esac
if [ "$day" -lt 1 ]; then
    printf '%s\n' 'DAY must be at least 1.' >&2
    exit 2
fi

year_dir=$(CDPATH= cd "$(dirname "$0")/.." && pwd)
day_name=$(printf 'day%02d' "$day")
target="$year_dir/$day_name"

case "$action" in
    new)
        if [ -e "$target" ] || [ -L "$target" ]; then
            printf '%s\n' "$day_name already exists; no files changed." >&2
            exit 1
        fi
        mkdir "$target"
        cp "$year_dir/_template/day/"*.go "$target/"
        mkdir "$target/testdata"
        : > "$target/input.txt"
        : > "$target/testdata/example.txt"
        printf '%s\n' "Created 2026/$day_name. Add your input and example, then implement part1 and part2."
        ;;
    run|example|bench)
        if [ ! -d "$target" ]; then
            printf '%s\n' "$day_name does not exist. Run make new DAY=$day first." >&2
            exit 1
        fi
        if [ "$action" = bench ]; then
            case "${3:-}" in
                '') benchmark='^BenchmarkPart[12]$' ;;
                1|2) benchmark="^BenchmarkPart${3}\$" ;;
                *)
                    printf '%s\n' 'PART must be 1 or 2, or omitted to measure both parts.' >&2
                    exit 2
                    ;;
            esac
            cd "$year_dir"
            exec go test "./$day_name" -run '^$' -bench "$benchmark" -benchmem -benchtime "${4:-1s}"
        fi
        input="$day_name/input.txt"
        if [ "$action" = example ]; then
            input="$day_name/testdata/example.txt"
        fi
        cd "$year_dir"
        exec go run "./$day_name" -input "$input"
        ;;
    *)
        printf '%s\n' "Unknown command: $action" >&2
        exit 2
        ;;
esac
