package main

import (
	s "aoc26/internal/stringUtils"
	"fmt"
	"math"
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

func gauss(n int) int {
	// formula that returns the number obtained by summing the n-previous values
	// triangular numbers
	// Tn = 1 + 2 + 3 +...+ n = (n*(n+1))/2
	return (n * (n + 1)) / 2
}

func findIndexInSeed(i int, seed string) rune {
	index := i

	// backtrack the index i to the original position in the seed
	for index > len(seed) {
		charOutOfSeed := index - len(seed)

		// each step n adds (n*(n+1) // 2) chars.
		// invert the formula to find the step that added the char at the target index
		targetStep := int((math.Sqrt(float64(1+8*charOutOfSeed)-1) / 2))
		if targetStep*(targetStep+1)/2 < charOutOfSeed {
			targetStep++
		}

		prevLen := len(seed) + (targetStep-1)*targetStep/2

		// find position in the reversed chunk
		offset := index - prevLen

		// reverse the copied chunk
		// index 1 -> 2n-1
		// index n -> n
		index = 2*targetStep - offset
	}

	return rune(seed[index-1])
}

func partTwo(input []string) string {
	// parse seed
	seed := strings.Fields(input[0])[1]
	// parse pw start
	start, _ := strconv.Atoi(strings.Fields(input[1])[2])
	// parse pw length
	length, _ := strconv.Atoi(strings.Fields(input[2])[2])

	start += 100000000000000

	pass := ""
	for i := 0; i < length; i++ {
		pass += string(findIndexInSeed(start+i, seed))
	}
	return pass
}
