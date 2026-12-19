package work

import "testing"

func BenchmarkFib(b *testing.B) {
	for i := 0; i < b.N; i++ {
		_ = Fib(30)
	}
}

func BenchmarkFibFast(b *testing.B) {
	for i := 0; i < b.N; i++ {
		_ = FibFast(30)
	}
}

func TestFibEqual(t *testing.T) {
	for n := 0; n <= 20; n++ {
		if Fib(n) != FibFast(n) {
			t.Fatalf("mismatch at %d: %d != %d", n, Fib(n), FibFast(n))
		}
	}
}
