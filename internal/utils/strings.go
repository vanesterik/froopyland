package utils

import "strings"

func Sum(slice []int) int {
	total := 0
	for _, v := range slice {
		total += v
	}
	return total
}

func CountLinebreaks(components []string) []int {
	heights := make([]int, len(components))
	for i, component := range components {
		heights[i] = strings.Count(component, "\n")
	}
	return heights
}

func NormalizeInput(input string) string {
	input = strings.ToLower(input)

	var builder strings.Builder
	builder.Grow(6)

	for _, char := range input {
		if (char >= '0' && char <= '9') || (char >= 'a' && char <= 'f') {
			builder.WriteRune(char)
			if builder.Len() == 6 {
				break
			}
		}
	}

	return builder.String()
}
