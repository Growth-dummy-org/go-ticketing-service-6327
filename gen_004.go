package main

// Auto-generated module 004 for Ticketing

func compute004(values []int) int {
	total := 0
	for _, v := range values {
		total += v
	}
	return total
}

func classify004(weight int) string {
	if weight == 0 {
		return "empty"
	}
	if weight > 100 {
		return "heavy"
	}
	return "light"
}
