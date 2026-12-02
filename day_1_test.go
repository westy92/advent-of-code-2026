package main

import "testing"

const day1Example = `
57
57
55
57
76
78
57
45
43
78
43
76
43
78
57
45
57
76
43
43
76
`

func TestDay1(t *testing.T) {
	runCases(t, 1, []testCase{
		{part: 1, input: day1Example, want: 186276},
		{part: 2, input: day1Example, want: 193050},
	})
}
