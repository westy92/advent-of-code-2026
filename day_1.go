package main

import (
	"strconv"

	"github.com/emirpasic/gods/trees/binaryheap"
	"github.com/emirpasic/gods/utils"
)

type NumCount struct {
	Num   int
	Count int
}

func day1part1(lines []string) int {
	numCounts := map[int]int{}

	for _, text := range lines {
		num, err := strconv.Atoi(text)
		if err != nil {
			continue
		}

		existing, ok := numCounts[num]
		if ok {
			numCounts[num] = existing + 1
		} else {
			numCounts[num] = 1
		}
	}

	// max heap of ints
	heap := binaryheap.NewWith(func(a, b any) int {
		return -utils.IntComparator(a.(NumCount).Count, b.(NumCount).Count)
	})

	// add all the counts to the heap
	for num, count := range numCounts {
		heap.Push(NumCount{
			Num:   num,
			Count: count,
		})
	}

	// pop the top 3
	var total int = 1
	for range 3 {
		if !heap.Empty() {
			anyCount, _ := heap.Pop()
			thingCount := anyCount.(NumCount)
			total *= thingCount.Num
		}
	}
	return total
}

func day1part2(lines []string) int {
	numCounts := map[int]int{}

	for _, text := range lines {
		num, err := strconv.Atoi(text)
		if err != nil {
			continue
		}

		existing, ok := numCounts[num]
		if ok {
			numCounts[num] = existing + 1
		} else {
			numCounts[num] = 1
		}
	}

	// min heap of ints
	heap := binaryheap.NewWith(func(a, b any) int {
		return utils.IntComparator(a.(NumCount).Count, b.(NumCount).Count)
	})

	// add all the counts to the heap
	for num, count := range numCounts {
		heap.Push(NumCount{
			Num:   num,
			Count: count,
		})
	}

	// pop the top 3
	var total int = 1
	for range 3 {
		if !heap.Empty() {
			anyCount, _ := heap.Pop()
			thingCount := anyCount.(NumCount)
			total *= thingCount.Num
		}
	}
	return total
}
