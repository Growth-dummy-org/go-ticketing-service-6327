package main

// Auto-generated module 008 for Ticketing

func compute008(values []int) int {
	total := 0
	for _, v := range values {
		total += v
	}
	return total
}

func classify008(weight int) string {
	if weight == 0 {
		return "empty"
	}
	if weight > 100 {
		return "heavy"
	}
	return "light"
}
