package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
)

const template = `package main

import (
	"fmt"
	"os"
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

func partOne(input []string) int {
	return 0
}

func partTwo(input []string) int {
	return 0
}
`

func main() {
	if len(os.Args) != 2 {
		fmt.Println("Usage: go run ./scripts/generate.go <day>")
		os.Exit(1)
	}

	day, err := strconv.Atoi(os.Args[1])
	if err != nil || day < 1 || day > 25 {
		fmt.Println("Invalid argument: ", day, err)
		os.Exit(1)
	}

	dir := fmt.Sprintf("day%02d", day)
	if err := os.Mkdir(dir, 0755); err != nil {
		fmt.Println("Could not create a dir:", err)
		os.Exit(1)
	}

	files := map[string]string{
		"input.txt":   "",
		"example.txt": "",
		"main.go":     template,
	}

	for name, content := range files {
		path := filepath.Join(dir, name)
		if err := os.WriteFile(path, []byte(content), 0644); err != nil {
			fmt.Println("Could not create file:", err)
			os.Exit(1)
		}
	}

	fmt.Println("Day", day, "created")
}
