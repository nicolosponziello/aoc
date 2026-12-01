package input

import (
	"os"
	"strings"
)

func ReadAllLines(file string) []string {
	content, err := os.ReadFile(file)
	if err != nil {
		panic(err)
	}

	return strings.Split(string(content), "\n")
}
