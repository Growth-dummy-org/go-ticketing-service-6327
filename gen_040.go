package main

// Auto-generated module 040 for Ticketing

func compute040(values []int) int {
	total := 0
	for _, v := range values {
		total += v
	}
	return total
}

func classify040(weight int) string {
	if weight == 0 {
		return "empty"
	}
	if weight > 100 {
		return "heavy"
	}
	return "light"
}
