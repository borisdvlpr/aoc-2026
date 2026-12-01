# Advent of Code 2026

Style and workflow guide for writing AoC 2026 solutions in Go. Follow these
conventions so every day is consistent, simple to read, and fast to run.

## Repository layout

- One directory per day: `aoc-2026/1/`, `aoc-2026/2/`, … `aoc-2026/25/`.
- Each day is a self-contained Go module with four files:
  - `main.go`      — entry point, runs the parts
  - `part_one.go`  — solution to part 1
  - `part_two.go`  — solution to part 2
  - `input.txt`    — the day's input
- `aoc-2026/template/` is the scaffold copied into each new day.
- `go.mod` is always `module example.com/m` (no external dependencies).

## New day checklist

1. `cp -r template N` (where `N` is the day number).
2. Paste the day's input into `N/input.txt`.
3. Implement `partOne()` in `N/part_one.go`.
4. When part 1 is done, uncomment `partTwo()` in `N/main.go` and implement it.
5. Run with `go run .` from inside `N/`.

## Template

`main.go`:
```go
package main

import "fmt"

func main() {
	fmt.Println("Part 1:")
	partOne()
	// fmt.Println("Part 2:")
	// partTwo()
}
```

`part_one.go`:
```go
package main

func partOne() {

}
```

`part_two.go`:
```go
package main

func partTwo() {

}
```

`go.mod`:
```
module example.com/m

go 1.22.4
```

## Conventions

- **Standard library only** (`fmt`, `os`, `strconv`, `strings`, `math`,
  `sort`, `slices`). No third-party packages, no regex.
- **Input reading**: `os.ReadFile("input.txt")`, then split with
  `strings.Split` (on `"\n"`, `"\n\n"`, `","`, `" "`, … as the input needs).
- **Error handling**: always `panic(err)`. When a day needs a lot of parsing,
  collapse `if err != nil { panic(err) }` with a `must` helper defined in
  `part_one.go` (shared with `part_two.go` via the same package):
  ```go
  func must[T any](a T, err error) T {
      if err != nil {
          panic(err)
      }
      return a
  }

  f := must(os.ReadFile("input.txt"))
  n := must(strconv.Atoi(s))
  ```
- **Output**: print the answer with `fmt.Println(answer)` at the end of the
  part function.
- **One package `main` per day.** Helper functions and types defined in
  `part_one.go` are visible to `part_two.go` (they compile together), so
  share them instead of duplicating. Part 2 may re-read and re-parse its own
  input when that is simpler than refactoring.

## Naming

- Short, terse names are preferred: single-letter locals (`f`, `l`, `r`, `m`,
  `c`, `s`, `i`, `j`, `x`, `y`, `n`, `v`), abbreviated plurals (`pts`, `lns`,
  `vals`, `dists`).
- Functions are lowercase, verb-first, and short (`findLowest`, `checkPos`,
  `parseNum`, `iterate`, `search`, `calculate`).
- Types are unexported and minimal, with lowercase fields:
  ```go
  type Point struct {
      x int
      y int
  }
  ```
- Helper functions are top-level and do one thing. Comments are used only for
  non-obvious logic, not to explain obvious code.

## Structure & practices

- **Grids** as `[]string`, indexed `mp[y][x]`, mutated in place:
  `mp[y] = mp[y][:x] + "x" + mp[y][x+1:]`. Or `[][]string` via
  `strings.Split(line, "")` when characters must be modified by rune.
- **Recursion + memoization** for hard parts, using a `map` keyed by string or
  position.
- **Preallocate** slices when the length is known: `make([]int, n)`.
- **Bit operations** for fast iteration and arithmetic: `1<<n`, `rra<<3|d`.
- **`strings.Builder`** when building a string piece by piece.
- **`slices` helpers** (`Contains`, `Sort`, `SortFunc`, `Clone`) over manual
  equivalents.

## Principles

- **Simple**: prefer the straightforward algorithm; do the obvious thing first
  and optimize only if it is too slow.
- **Easily readable**: short functions, descriptive-enough names, minimal
  comments, no cleverness that obscures intent.
- **High performance**: preallocated slices, memoization, integer/bit math,
  and O(n) passes over maps and slices instead of repeated scans.
