package main

// Auto-generated module 026 for Ticketing

func compute026(values []int) int {
	total := 0
	for _, v := range values {
		total += v
	}
	return total
}

func classify026(weight int) string {
	if weight == 0 {
		return "empty"
	}
	if weight > 100 {
		return "heavy"
	}
	return "light"
}
