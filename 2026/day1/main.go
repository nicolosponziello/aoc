package main

import (
	"aoc26/libs"
	"fmt"
	"strconv"
	"strings"
	"time"
	"container/heap"
)

const sampleInput = `57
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
76`

func convertToIntArray(input string) []int {
	res := []int{}
	data := strings.Split(input, "\n")
	for _, element := range data {
		converted, err := strconv.Atoi(element)
		if err != nil {
			panic(err)
		}
		res = append(res, converted)
	}

	return res
}

func convertToLineInts(input []string) []int {
	var res []int
	for _, line := range input {
		if line == "" {
			continue
		}
		converted, err := strconv.Atoi(line)
		if err != nil {
			panic(err)
		}
		res = append(res, converted)
	}
	return res
}

func main() {
	input := libs.ReadAllLines("./input.txt")
	data := convertToLineInts(input)

	partOne(data)
	partTwo(data)
}

func partOne(data []int) {
	start := time.Now()

	maxHeap := &libs.EntryHeap{Max: true}
	heap.Init(maxHeap)

	mapped := make(map[int]int)
	for _, element := range data {
		if _, exists := mapped[element]; !exists {
			mapped[element] = 0
		}
		mapped[element] = mapped[element] + 1
	}

	for k, v := range mapped {
		heap.Push(maxHeap, libs.Entry{k, v})
	}

	res := heap.Pop(maxHeap).(libs.Entry).Key *heap.Pop(maxHeap).(libs.Entry).Key * heap.Pop(maxHeap).(libs.Entry).Key
	fmt.Printf("Part one (heap): %d (%d us)\n", res, time.Since(start).Microseconds())
}

func partTwo(data []int) {
	start := time.Now()

	minHeap := &libs.EntryHeap{Max: false}
	heap.Init(minHeap)

	mapped := make(map[int]int)
	for _, element := range data {
		if _, exists := mapped[element]; !exists {
			mapped[element] = 0
		}
		mapped[element] = mapped[element] + 1
	}

	for k, v := range mapped {
		heap.Push(minHeap, libs.Entry{k, v})
	}

	res := heap.Pop(minHeap).(libs.Entry).Key *heap.Pop(minHeap).(libs.Entry).Key * heap.Pop(minHeap).(libs.Entry).Key
	fmt.Printf("Part two (heap): %d (%d us)\n", res, time.Since(start).Microseconds())
}
