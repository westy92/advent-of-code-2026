# Advent of Code 2026

## Running

Put your puzzle input in `input.txt`, then run a day:

```shell
go run . 1
go run . 1 other-input.txt   # optional: use a different input file
```

## Testing

Each day has a `day_N_test.go` that checks both parts against the puzzle's example input and answer:

```shell
go test ./...
go test -run Day1 ./...      # one day
```

## Adding a day

1. Create `day_N.go` with `dayNpart1(lines []string) int` and `dayNpart2(lines []string) int`.
2. Register it in the `days` map in `main.go`.
3. Add `day_N_test.go` using the example from the puzzle text.
