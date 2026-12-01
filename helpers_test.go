package main

import (
	"strings"
	"testing"
)

// example turns a raw-string puzzle example into lines, ignoring the
// leading/trailing newline that backtick literals naturally include.
func example(s string) []string {
	return strings.Split(strings.Trim(s, "\n"), "\n")
}

// checkDay runs both parts of a day against the puzzle example.
// Pass 0 for an answer you don't know yet and that part is skipped.
func checkDay(t *testing.T, day int, input string, want1, want2 int) {
	t.Helper()
	parts, ok := days[day]
	if !ok {
		t.Fatalf("day %d not registered in main.go", day)
	}
	lines := example(input)
	for i, want := range []int{want1, want2} {
		t.Run("part "+string(rune('1'+i)), func(t *testing.T) {
			if want == 0 {
				t.Skip("no expected answer yet")
			}
			if got := parts[i](lines); got != want {
				t.Errorf("got %d, want %d", got, want)
			}
		})
	}
}
