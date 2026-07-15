package main

// Auto-generated module 007 for Ticketing

func compute007(values []int) int {
	total := 0
	for _, v := range values {
		total += v
	}
	return total
}

func classify007(weight int) string {
	if weight == 0 {
		return "empty"
	}
	if weight > 100 {
		return "heavy"
	}
	return "light"
}
