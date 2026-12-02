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
go test -run Day1/part_2 ./... # one part
```

Each test is a table of cases: the part, the example input, and the expected answer. Add as many rows per part as the puzzle gives examples:

```go
func TestDay2(t *testing.T) {
	runCases(t, 2, []testCase{
		{part: 1, input: day2Example, want: 142},
		{part: 2, input: "a different example", want: 281},
	})
}
```

If you don't know an answer yet, put any placeholder: the failing test prints what your code returned (`got 1234, want 0`).

## Adding a day

1. Create `day_N.go` with `dayNpart1(lines []string) int` and `dayNpart2(lines []string) int`.
2. Register it in the `days` map in `main.go`.
3. Add `day_N_test.go` with the example from the puzzle text.
