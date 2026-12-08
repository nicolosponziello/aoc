package main

import (
	"aoc26/internal/input"
	"aoc26/internal/slice"
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

func partOne(data []string) {
	buttons := strings.Split(data[0], " ")

	numbers := exploreButtons(buttons, false, 3)

	fmt.Println("Part 1: ", slice.Sum(numbers))
}

func partTwo(data []string) {
	buttons := strings.Split(data[0], " ")

	// kinda cheating but it works
	numbers := exploreButtons(buttons, true, 1000)

	fmt.Println("Part 2: ", slice.Sum(numbers))
}

func exploreButtons(buttons []string, limit bool, maxButtons int) []int {
	visited := make(map[int]bool)
	values := []int{0}

	for range maxButtons {
		var next []int
		for _, n := range values {
			for _, button := range buttons {
				value := executeAction(n, button)
				if limit && value > 9999 {
					value = n
				}

				if visited[value] == false {
					visited[value] = true
					next = append(next, value)
				}
			}
		}
		values = next
	}

	return slices.Collect(maps.Keys(visited))
}

func exampleOne() {
	data := input.ReadAllLines("./example.txt", true)
	buttons := strings.Split(data[0], " ")

	numbers := exploreButtons(buttons, false, 3)

	fmt.Println("Example 1: ", slice.Sum(numbers))
}

var appendRegEx = regexp.MustCompile(`\[([0-9]+)\]`)
var multiplyRegEx = regexp.MustCompile(`\[\*([0-9])\]`)
var divideRegEx = regexp.MustCompile(`\[\/([0-9])\]`)
var replaceRegEx = regexp.MustCompile(`\[([0-9])->([0-9])\]`)
var octRegEx = regexp.MustCompile(`\[oct]`)
var bkspRegEx = regexp.MustCompile(`\[bksp\]`)

func executeAction(input int, action string) int {
	var actionBytes = []byte(action)

	if appendRegEx.Match(actionBytes) {
		match := appendRegEx.FindStringSubmatch(action)
		value, _ := strconv.Atoi(match[1])
		return input*10 + value
	}

	if multiplyRegEx.Match(actionBytes) {
		match := multiplyRegEx.FindStringSubmatch(action)
		value, _ := strconv.Atoi(match[1])
		return input * value
	}

	if divideRegEx.Match(actionBytes) {
		match := divideRegEx.FindStringSubmatch(action)
		value, _ := strconv.Atoi(match[1])
		return input / value
	}

	if replaceRegEx.Match(actionBytes) {
		match := replaceRegEx.FindStringSubmatch(action)
		from := match[1]
		to := match[2]
		value, _ := strconv.Atoi(strings.ReplaceAll(strconv.FormatInt(int64(input), 10), from, to))
		return value
	}

	if octRegEx.Match(actionBytes) {
		value, _ := strconv.ParseInt(strconv.FormatInt(int64(input), 8), 10, 64)
		return int(value)
	}

	if bkspRegEx.Match(actionBytes) {
		if input < 10 {
			return 0
		}

		return input / 10
	}

	return input
}

func main() {
	fmt.Println("--- Day 5: Rhythmic Factory ---")
	data := input.ReadAllLines("./input.txt", true)

	exampleOne()
	partOne(data)
	partTwo(data)
}
