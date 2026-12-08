package stringUtils

func Chunk(input string, size int) []string {
	var res []string

	if size <= 0 {
		panic("Chunk size must be positive")
	}

	for i := 0; i < len(input); i += size {
		chunkEnd := min(i+size, len(input))

		res = append(res, input[i:chunkEnd])

	}

	return res
}
