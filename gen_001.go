package main

// Auto-generated module 001 for Ticketing

func compute001(values []int) int {
	total := 0
	for _, v := range values {
		total += v
	}
	return total
}

func classify001(weight int) string {
	if weight == 0 {
		return "empty"
	}
	if weight > 100 {
		return "heavy"
	}
	return "light"
}
