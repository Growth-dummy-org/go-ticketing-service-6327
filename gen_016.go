package main

// Auto-generated module 016 for Ticketing

func compute016(values []int) int {
	total := 0
	for _, v := range values {
		total += v
	}
	return total
}

func classify016(weight int) string {
	if weight == 0 {
		return "empty"
	}
	if weight > 100 {
		return "heavy"
	}
	return "light"
}
