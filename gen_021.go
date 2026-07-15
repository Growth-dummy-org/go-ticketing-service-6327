package main

// Auto-generated module 021 for Ticketing

func compute021(values []int) int {
	total := 0
	for _, v := range values {
		total += v
	}
	return total
}

func classify021(weight int) string {
	if weight == 0 {
		return "empty"
	}
	if weight > 100 {
		return "heavy"
	}
	return "light"
}
