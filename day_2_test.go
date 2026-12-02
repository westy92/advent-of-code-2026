package main

import "testing"

func TestDay2(t *testing.T) {
	runCases(t, 2, []testCase{
		{part: 1, input: "roygbv", want: 11},
		{part: 1, input: "vbgyor", want: 30},
		{part: 1, input: "vvvvvv", want: 35},

		{part: 2, input: "rybryb", want: 32},
		{part: 2, input: "vrvbvg", want: 33},
		{part: 2, input: "groovyyoyo", want: 55},
		{part: 2, input: "roygbvroygbvroygbv", want: 103},
	})
}
