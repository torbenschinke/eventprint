package main

import (
	"regexp"
	"strconv"
)

// parseSize liest "800x480".
func parseSize(s string) (int, int, bool) {
	m := regexp.MustCompile(`^(\d+)x(\d+)$`).FindStringSubmatch(s)
	if m == nil {
		return 0, 0, false
	}

	w, _ := strconv.Atoi(m[1])
	h, _ := strconv.Atoi(m[2])

	return w, h, w > 0 && h > 0
}
