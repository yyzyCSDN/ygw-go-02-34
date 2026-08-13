package window

import (
	"testing"
)

func TestRangeValidation(t *testing.T) {
	if _, err := Range([]string{"a"}, -1, 0); err == nil {
		t.Fatal("expected error")
	}
}
