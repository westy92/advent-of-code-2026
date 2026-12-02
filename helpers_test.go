package main

import (
	"fmt"
	"strings"
	"testing"
)

// example turns a raw-string puzzle example into lines, ignoring the
// leading/trailing newline that backtick literals naturally include.
func example(s string) []string {
	return strings.Split(strings.Trim(s, "\n"), "\n")
}

// testCase is one example from a puzzle: which part it's for, the example
// input, and the expected answer.
type testCase struct {
	part  int
	input string
	want  int
}

// runCases runs each case as a subtest named "part N #k".
func runCases(t *testing.T, day int, cases []testCase) {
	t.Helper()
	seen := map[int]int{}
	for _, tc := range cases {
		seen[tc.part]++
		t.Run(fmt.Sprintf("part %d #%d", tc.part, seen[tc.part]), func(t *testing.T) {
			checkDayPart(t, day, tc.part, tc.input, tc.want)
		})
	}
}

// checkDayPart runs one part (1 or 2) of a day against an example.
func checkDayPart(t *testing.T, day, part int, input string, want int) {
	t.Helper()
	parts, ok := days[day]
	if !ok {
		t.Fatalf("day %d not registered in main.go", day)
	}
	if part < 1 || part > len(parts) {
		t.Fatalf("invalid part %d", part)
	}
	if got := parts[part-1](example(input)); got != want {
		t.Errorf("got %d, want %d", got, want)
	}
}
