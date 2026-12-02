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

// checkDay runs both parts of a day against the puzzle example.
func checkDay(t *testing.T, day int, input string, want1, want2 int) {
	t.Helper()
	for i, want := range []int{want1, want2} {
		part := i + 1
		t.Run(fmt.Sprintf("part %d", part), func(t *testing.T) {
			checkDayPart(t, day, part, input, want)
		})
	}
}

// checkDayPart runs one part (1 or 2) of a day against an example.
// Use it directly when a puzzle gives a different example for each part.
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
