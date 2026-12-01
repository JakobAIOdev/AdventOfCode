.PHONY: help new run example bench fmt vet

BENCHTIME ?= 1s

help:
	@printf '%s\n' \
	  'make new DAY=2      Create a new day for 2026' \
	  'make run DAY=1      Run with your puzzle input' \
	  'make example DAY=1  Run with the example input' \
	  'make bench DAY=1    Measure runtime and allocations for both parts' \
	  '                   Optional: PART=1 or PART=2, BENCHTIME=3s' \
	  'make fmt            Format Go code in 2026' \
	  'make vet            Check Go code in 2026'

new run example:
	@sh 2026/scripts/day.sh "$@" "$(DAY)"

bench:
	@sh 2026/scripts/day.sh bench "$(DAY)" "$(PART)" "$(BENCHTIME)"

fmt:
	@cd 2026 && go fmt ./...

vet:
	@cd 2026 && go vet ./...
