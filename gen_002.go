package main

// Auto-generated module 002 for Ticketing

func compute002(values []int) int {
	total := 0
	for _, v := range values {
		total += v
	}
	return total
}

func classify002(weight int) string {
	if weight == 0 {
		return "empty"
	}
	if weight > 100 {
		return "heavy"
	}
	return "light"
}
