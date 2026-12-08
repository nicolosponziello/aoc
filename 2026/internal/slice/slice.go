package slice

func Sum(input []int) int {
	sum := 0

	for _, el := range input {
		sum += el
	}

	return sum
}
