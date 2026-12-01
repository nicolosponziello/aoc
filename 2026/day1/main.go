package main

import (
	"aoc26/libs"
	"fmt"
	"sort"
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

type Entry struct {
	Key   int
	Value int
}

func computeValue(values [3]Entry) int64 {
	return int64(values[0].Key) * int64(values[1].Key) * int64(values[2].Key)
}

func partOne(data []int) {
	start := time.Now()
	mapped := make(map[int]int)
	for _, element := range data {
		if _, exists := mapped[element]; !exists {
			mapped[element] = 0
		}
		mapped[element] = mapped[element] + 1
	}

	entries := make([]Entry, 0, len(mapped))
	for k, v := range mapped {
		entries = append(entries, Entry{k, v})
	}

	sort.Slice(entries, func(i, j int) bool {
		return entries[i].Value > entries[j].Value
	})

	fmt.Printf("Part one: %d (%d us)\n", computeValue([3]Entry(entries)), time.Since(start).Microseconds())
}

func partTwo(data []int) {
	start := time.Now()

	mapped := make(map[int]int)
	for _, element := range data {
		if _, exists := mapped[element]; !exists {
			mapped[element] = 0
		}
		mapped[element] = mapped[element] + 1
	}

	entries := make([]Entry, 0, len(mapped))
	for k, v := range mapped {
		entries = append(entries, Entry{k, v})
	}

	sort.Slice(entries, func(i, j int) bool {
		return entries[i].Value < entries[j].Value
	})

	fmt.Printf("Part two: %d (%d us)\n", computeValue([3]Entry(entries)), time.Since(start).Microseconds())
}

func main() {
	input := libs.ReadAllLines("./input.txt")
	data := convertToLineInts(input)

	partOne(data)

	partTwo(data)
}
