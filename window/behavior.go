package window

import (
	"fmt"
)

func Range(values []string, start, end int) ([]string, error) {
	if start < 0 || end < start || end >= len(values) {
		return nil, fmt.Errorf("invalid range")
	}
	return append([]string(nil), values[start:end]...), nil
}
