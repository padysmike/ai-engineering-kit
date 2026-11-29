package main

import (
	"strings"
	"testing"
)

func TestQuestionOfLength_HasThatLengthAfterTrimming(t *testing.T) {
	for _, length := range []int{1, 4, 5, 6, 280, 281} {
		text := questionOfLength(length)

		if len(text) != length || strings.TrimSpace(text) != text {
			t.Errorf("questionOfLength(%d) = %q", length, text)
		}
	}
}
