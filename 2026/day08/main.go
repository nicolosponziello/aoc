package main

import (
	s "aoc26/internal/stringUtils"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {
	input, err := os.ReadFile("input.txt")
	if err != nil {
		panic(err)
	}

	lines := strings.Split(strings.TrimSpace(string(input)), "\n")

	fmt.Println("Part One:", partOne(lines))
	fmt.Println("Part Two:", partTwo(lines))
}

func partOne(input []string) string {
	// parse seed
	seed := strings.Fields(input[0])[1]
	// parse pw start
	start, _ := strconv.Atoi(strings.Fields(input[1])[2])
	// parse pw length
	length, _ := strconv.Atoi(strings.Fields(input[2])[2])

	word := seed

	for step := 1; len(word) < (start + length); step++ {
		toAppend := word[step-1 : (step-1)*2+1]
		word += s.Reverse(toAppend)
	}
	return word[start-1 : start+length-1]
}

func partTwo(input []string) string {
	// parse seed
	seed := strings.Fields(input[0])[1]
	// parse pw start
	start, _ := strconv.Atoi(strings.Fields(input[1])[2])
	// parse pw length
	length, _ := strconv.Atoi(strings.Fields(input[2])[2])

	start += 100000000000000
	word := seed

	for step := 1; len(word) < (start + length); step++ {
		if step%1000 == 0 {
			fmt.Println("Step: ", step, "word length:", len(word))
		}
		toAppend := word[step-1 : (step-1)*2+1]
		word += s.Reverse(toAppend)
	}
	return word[start-1 : start+length-1]
}
