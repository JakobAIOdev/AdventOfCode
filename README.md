<div align="center">

# 🎄 Advent of Code

**December puzzles. New languages. A growing collection of ideas.**

[![Current season: 2026](https://img.shields.io/badge/current_season-2026-15803d?style=flat-square)](2026/)
[![Go](https://img.shields.io/badge/Go-00ADD8?style=flat-square&logo=go&logoColor=white)](2026/)
[![Ruby](https://img.shields.io/badge/Ruby-CC342D?style=flat-square&logo=ruby&logoColor=white)](2025/ruby/)
[![C sharp](https://img.shields.io/badge/C%23-512BD4?style=flat-square)](2024/)

[Seasons](#-the-seasons) · [Quickstart](#-the-daily-routine) · [2026 guide](2026/README.md) · [Advent of Code](https://adventofcode.com/)

</div>

## 🗓️ The seasons

| Year                | Languages                                                                                                                                                     | Days with code | Coverage                                                                            |
| :------------------ | :------------------------------------------------------------------------------------------------------------------------------------------------------------ | :------------: | :---------------------------------------------------------------------------------- |
| **[2026 →](2026/)** | [![Go](https://img.shields.io/badge/Go-00ADD8?style=flat-square)](2026/)                                                                                      |   **4 / 12**   | ![33.3 percent](https://img.shields.io/badge/coverage-33.3%25-15803d?style=flat-square) |
| [2025](2025/)       | [![Ruby](https://img.shields.io/badge/Ruby-CC342D?style=flat-square)](2025/ruby/) [![Go](https://img.shields.io/badge/Go-00ADD8?style=flat-square)](2025/go/) |   **9 / 12**   | ![75 percent](https://img.shields.io/badge/coverage-75%25-15803d?style=flat-square) |
| [2024](2024/)       | [![C sharp](https://img.shields.io/badge/C%23-512BD4?style=flat-square)](2024/)                                                                               |   **3 / 25**   | ![12 percent](https://img.shields.io/badge/coverage-12%25-d97706?style=flat-square) |
| [2023](2023/)       | [![C sharp](https://img.shields.io/badge/C%23-512BD4?style=flat-square)](2023/)                                                                               |   **1 / 25**   | ![4 percent](https://img.shields.io/badge/coverage-4%25-d97706?style=flat-square)   |

Coverage counts unique days with solution code. A day can contain one or both
parts; implementations in multiple languages count as one day. Templates are
excluded. Percentages use each year's calendar size: **25 days in 2023–2024** and
**12 days in 2025–2026**. This is a repository snapshot as of **December 6, 2026**;
update the table as new solutions are added.

Calendar sizes: [2023](https://adventofcode.com/2023),
[2024](https://adventofcode.com/2024), [2025](https://adventofcode.com/2025),
[2026](https://adventofcode.com/2026/stats).

## ☕ The daily routine

This season uses **Go**, one module for the year, and a small set of Make commands.
Run these from the repository root:

```sh
# Set up a fresh day.
make new DAY=2

# Add the inputs and implement the parts.
make example DAY=2
make run DAY=2

# Measure runtime and memory allocations for each part.
make bench DAY=2
```

| Command              | What it does                                   |
| :------------------- | :--------------------------------------------- |
| `make new DAY=2`     | Create `2026/day02` from the empty template    |
| `make example DAY=2` | Run both parts with the example input          |
| `make run DAY=2`     | Run both parts with your puzzle input          |
| `make bench DAY=2`   | Measure runtime and allocations for both parts |
| `make fmt`           | Format the Go code for 2026                    |
| `make vet`           | Run Go's static checks for 2026                |
| `make`               | Show the command overview                      |

New-day setup preserves existing folders. `DAY=2` and `DAY=02` both select `day02`.
You need Go **1.27.4 or newer** and Make.

## 🧩 Inside a day

```text
2026/day02/
├── main.go              # Read the file and print results
├── solution.go          # Parse the input; implement part1 and part2
├── benchmark_test.go    # Measure each part's runtime and allocations
├── input.txt            # Personal puzzle input; ignored by Git
└── testdata/
    └── example.txt      # Example input for manual runs
```

Each day is an independent `package main`. Input types and helpers can follow the
needs of the puzzle. The generated parts contain TODOs until implemented.
Benchmarks report `ns/op`, `B/op`, and `allocs/op`; use `PART=1` or `PART=2` to
measure a single part.

Read the **[2026 guide →](2026/README.md)** for setup details and direct Go commands.

---

Puzzles by [Eric Wastl](https://adventofcode.com/about). Solutions and experiments by
[Jakob](https://github.com/JakobAIOdev).
