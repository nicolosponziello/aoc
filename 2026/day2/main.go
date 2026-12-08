package main

import (
	"aoc26/internal/input"
	"fmt"
	"strings"
)

const (
	testInput1 = "roygbv"
	testInput2 = "vbgyor"
	testInput3 = "vvvvvv"
)

var indexes = map[string]int{
	"r": 1,
	"o": 2,
	"y": 3,
	"g": 4,
	"b": 5,
	"v": 6,
}

func computeDistance(currentElement string, nextElement string) int {
	currentIndex := indexes[currentElement]
	nextIndex := indexes[nextElement]

	if currentIndex == nextIndex {
		return len(indexes)
	}

	if currentIndex < nextIndex {
		return nextIndex - currentIndex
	}

	return (6 - currentIndex) + nextIndex
}

func executeProgram(input string) int {
	distance := 0
	currentChar := "r"
	for index := range input {
		nextChar := string(input[index])
		distance += computeDistance(currentChar, nextChar)
		currentChar = nextChar
	}
	return distance
}

func test() {
	distance1 := executeProgram(testInput1)
	distance2 := executeProgram(testInput2)
	distance3 := executeProgram(testInput3)

	fmt.Printf("distance(%s) = %d should be 11\n", testInput1, distance1)
	fmt.Printf("distance(%s) = %d should be 30\n", testInput2, distance2)
	fmt.Printf("distance(%s) = %d should be 35\n", testInput3, distance3)

	fmt.Printf("Rearrange vrvbvg = %s (rvvvbg)\n", rearrangeProgram("vrvbvg"))
	fmt.Printf("Rearranged groovyyoyo = %d (55)\n", executeProgram(rearrangeProgram("groovyyoyo")))
	fmt.Printf("Rearranged roygbvroygbvroygbv = %d (103)\n", executeProgram(rearrangeProgram("roygbvroygbvroygbv")))
}

func partOne(data string) {
	res := executeProgram(data)
	fmt.Printf("Part one: %d\n", res)
}

type Entry struct {
	Key   string
	Value int
}

func rearrangeProgram(program string) string {
	frequencyMap := make(map[string]int)
	for _, char := range program {
		if _, exists := frequencyMap[string(char)]; !exists {
			frequencyMap[string(char)] = 0
		}
		frequencyMap[string(char)]++
	}

	var entries []Entry
	for k, v := range frequencyMap {
		entries = append(entries, Entry{Key: k, Value: v})
	}

	var res strings.Builder
	currentChar := "r"
	for range len(entries) {
		biggest := findBiggest(currentChar, entries)
		for range biggest.Value {
			res.WriteString(biggest.Key)
		}
		currentChar = biggest.Key

		// remove entry
		for i, e := range entries {
			if e == biggest {
				entries = append(entries[:i], entries[i+1:]...)
				break
			}
		}
	}
	return res.String()
}

func findBiggest(current string, entries []Entry) Entry {
	biggest := Entry{}
	biggestDistance := 0
	for _, entry := range entries {
		distance := computeDistance(current, entry.Key)
		if distance >= biggestDistance {
			biggest = entry
			biggestDistance = distance
		}
	}

	return biggest
}

func partTwo(data string) {
	newProgram := rearrangeProgram(data)
	fmt.Printf("Part two: %d\n", executeProgram(newProgram))
}

func main() {
	test()
	data := input.ReadAllLines("./input.txt", true)[0]
	partOne(data)
	partTwo(data)
}
