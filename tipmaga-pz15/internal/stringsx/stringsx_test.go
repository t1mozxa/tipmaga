package stringsx

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// TestClip — подзадачи t.Run для граничных случаев.
func TestClip(t *testing.T) {
	tests := []struct {
		name string
		s    string
		max  int
		want string
	}{
		{"empty string", "", 5, ""},
		{"empty string max 0", "", 0, ""},
		{"max 0", "hello", 0, ""},
		{"max negative", "hello", -3, ""},
		{"max equals len", "hello", 5, "hello"},
		{"max greater len", "hi", 10, "hi"},
		{"max less len", "hello", 2, "he"},
		{"max 1", "abc", 1, "a"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Clip(tt.s, tt.max)
			assert.Equal(t, tt.want, got)
		})
	}
}
