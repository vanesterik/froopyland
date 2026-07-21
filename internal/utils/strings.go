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
