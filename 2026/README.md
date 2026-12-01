# Go workflow guide

Setup, inputs, and performance benchmarks for the 2026 Go solutions.

[← Repository overview](../README.md)

Requires Go **1.27.4 or newer** and Make.

## Start a new day

Run Make from the **repository root**:

```sh
make new DAY=2
```

This creates `2026/day02/` with an empty puzzle input, an empty example input,
and the Go files below. Existing day folders are preserved.
`DAY=2` and `DAY=02` both select `day02`.

```text
day02/
├── main.go              # Input path, file reading, errors, output
├── solution.go          # Parsing, part1, part2
├── benchmark_test.go    # Runtime and allocation benchmarks for each part
├── input.txt            # Your puzzle input; ignored by Git
└── testdata/
    └── example.txt      # Example input; included in Git
```

1. Fill in `input.txt` and `testdata/example.txt`.
2. Implement `part1` and `part2` in `solution.go`.
3. Run the example, the puzzle input, and the benchmarks:

```sh
make example DAY=2
make run DAY=2
make bench DAY=2
```

The generated parts contain `TODO` panics until implemented. Use `PART=1` to
benchmark Part 1 while Part 2 is still unfinished.

## Commands

| From the repository root | Purpose |
| :--- | :--- |
| `make new DAY=2` | Scaffold a new day |
| `make example DAY=1` | Run the example |
| `make run DAY=1` | Run the puzzle input |
| `make bench DAY=1` | Measure both parts with the puzzle input |
| `make bench DAY=1 PART=1` | Measure only Part 1 |
| `make bench DAY=1 PART=2` | Measure only Part 2 |
| `make fmt` | Format the Go code |
| `make vet` | Run Go's static checks |
| `make` | Show help |

The Make commands target **2026**. Each day is its own `package main` inside the
shared module; new days do not need another `go.mod`.

## Runtime and memory

```sh
make bench DAY=1
make bench DAY=1 PART=2
make bench DAY=1 BENCHTIME=3s
```

| Metric | Meaning |
| :--- | :--- |
| `ns/op` | Average time per invocation, in nanoseconds |
| `B/op` | Heap bytes allocated per invocation |
| `allocs/op` | Number of heap allocations per invocation |

The memory metrics measure allocation activity per invocation. Peak memory usage
is a separate measurement. The default benchmark duration is one second per part;
`BENCHTIME` changes that duration.

Benchmarks read `input.txt` and parse it once before timing. Each measured
iteration runs the calculation. For the existing frequency-based solution, this
includes counting and sorting, which prepare the input for either part.
The benchmark template calls each part with parsed input; adapt its setup when
your puzzle needs additional preparation. If a part changes its input, reset it
inside each iteration so every invocation starts with the same data.

Go discovers benchmarks through files ending in `_test.go`; these files contain
performance measurements. No expected puzzle answers need to be maintained.
See [Go's benchmark documentation](https://pkg.go.dev/testing#hdr-Benchmarks).

## Run Go directly

From the repository root:

```sh
cd 2026
go run ./day01 -input ./day01/input.txt
go run ./day01 -input ./day01/testdata/example.txt
go test ./day01 -run '^$' -bench '^BenchmarkPart[12]$' -benchmem
```

Inside `2026/day01`, `go run .` uses `input.txt` by default. Relative file paths
are resolved from your current working directory. Running a package with
`go run .` or `go run ./day01` includes all its Go files.

## Conventions

- Keep file reading and printing in `main.go`.
- Return results from `part1` and `part2` so they can be benchmarked directly.
- Choose an input type that fits the puzzle: lines, integers, a grid, or a struct.
- If a part modifies its input, give the other part an independent copy or parse again.
- Keep personal input in `input.txt` and examples in `testdata/`.
