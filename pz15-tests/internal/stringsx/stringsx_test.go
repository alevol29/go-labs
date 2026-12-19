package stringsx

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestClip(t *testing.T) {
	cases := []struct {
		name string
		in   string
		max  int
		want string
	}{
		{"empty", "", 5, ""},
		{"max zero", "hello", 0, ""},
		{"max negative", "hello", -3, ""},
		{"max equals length", "hello", 5, "hello"},
		{"max greater", "hello", 10, "hello"},
		{"cut", "hello", 3, "hel"},
		{"utf8", "привет", 3, "при"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			assert.Equal(t, c.want, Clip(c.in, c.max))
		})
	}
}
