package main

import (
	heapUtils "aoc26/internal/heapUtils"
	"aoc26/internal/input"
	"container/heap"
	"fmt"
	"strconv"
	"strings"
	"time"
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
	input := input.ReadAllLines("./input.txt", true)
	data := convertToLineInts(input)

	partOne(data)
	partTwo(data)
}

func partOne(data []int) {
	start := time.Now()

	maxHeap := &heapUtils.EntryHeap{Max: true}
	heap.Init(maxHeap)

	mapped := make(map[int]int)
	for _, element := range data {
		if _, exists := mapped[element]; !exists {
			mapped[element] = 0
		}
		mapped[element] = mapped[element] + 1
	}

	for k, v := range mapped {
		heap.Push(maxHeap, heapUtils.Entry{Key: k, Value: v})
	}

	res := heap.Pop(maxHeap).(heapUtils.Entry).Key * heap.Pop(maxHeap).(heapUtils.Entry).Key * heap.Pop(maxHeap).(heapUtils.Entry).Key
	fmt.Printf("Part one (heap): %d (%d us)\n", res, time.Since(start).Microseconds())
}

func partTwo(data []int) {
	start := time.Now()

	minHeap := &heapUtils.EntryHeap{Max: false}
	heap.Init(minHeap)

	mapped := make(map[int]int)
	for _, element := range data {
		if _, exists := mapped[element]; !exists {
			mapped[element] = 0
		}
		mapped[element] = mapped[element] + 1
	}

	for k, v := range mapped {
		heap.Push(minHeap, heapUtils.Entry{Key: k, Value: v})
	}

	res := heap.Pop(minHeap).(heapUtils.Entry).Key * heap.Pop(minHeap).(heapUtils.Entry).Key * heap.Pop(minHeap).(heapUtils.Entry).Key
	fmt.Printf("Part two (heap): %d (%d us)\n", res, time.Since(start).Microseconds())
}
