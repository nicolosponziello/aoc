package input

import (
	"os"
	"strings"
)

func ReadAllLines(file string, filterEmptyLines bool) []string {
	content, err := os.ReadFile(file)
	if err != nil {
		panic(err)
	}

	splitted := strings.Split(string(content), "\n")

	if filterEmptyLines {
		filtered := splitted[:0]
		for _, line := range splitted {
			if line == "" {
				continue
			}

			filtered = append(filtered, line)
		}
		return filtered
	}

	return splitted
}
