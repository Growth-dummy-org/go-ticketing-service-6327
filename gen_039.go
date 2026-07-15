package main

// Auto-generated module 039 for Ticketing

func compute039(values []int) int {
	total := 0
	for _, v := range values {
		total += v
	}
	return total
}

func classify039(weight int) string {
	if weight == 0 {
		return "empty"
	}
	if weight > 100 {
		return "heavy"
	}
	return "light"
}
