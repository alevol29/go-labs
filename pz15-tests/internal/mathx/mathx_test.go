package mathx

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSum_Table(t *testing.T) {
	cases := []struct {
		name string
		a, b int
		want int
	}{
		{"positive", 2, 3, 5},
		{"negative", -2, 3, 1},
		{"zeros", 0, 0, 0},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			assert.Equal(t, c.want, Sum(c.a, c.b))
		})
	}
}

func TestDivide_OkAndError(t *testing.T) {
	t.Run("ok", func(t *testing.T) {
		got, err := Divide(10, 2)
		require.NoError(t, err)
		assert.Equal(t, 5, got)
	})
	t.Run("divide by zero", func(t *testing.T) {
		_, err := Divide(10, 0)
		assert.ErrorIs(t, err, ErrDivideByZero)
	})
}

func BenchmarkSum(b *testing.B) {
	for i := 0; i < b.N; i++ {
		_ = Sum(123, 456)
	}
}
