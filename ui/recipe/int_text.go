package recipe

import (
	"strconv"
)

func intText(n int) string {
	if n == 0 {
		return ""
	}
	return strconv.Itoa(n)
}
