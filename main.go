package main

import (
	"fmt"
	"os"
	"strconv"
)

type part func(lines []string) int

var days = map[int][2]part{
	1: {day1part1, day1part2},
	2: {day2part1, day2part2},
}

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "usage: go run . <day> [input file]")
		os.Exit(1)
	}

	n, err := strconv.Atoi(os.Args[1])
	if err != nil {
		fmt.Fprintf(os.Stderr, "invalid day %q\n", os.Args[1])
		os.Exit(1)
	}

	parts, ok := days[n]
	if !ok {
		fmt.Fprintf(os.Stderr, "day %d not implemented\n", n)
		os.Exit(1)
	}

	path := "input.txt"
	if len(os.Args) > 2 {
		path = os.Args[2]
	}
	lines, err := readLines(path)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	fmt.Println("Part 1:", parts[0](lines))
	fmt.Println("Part 2:", parts[1](lines))
}
