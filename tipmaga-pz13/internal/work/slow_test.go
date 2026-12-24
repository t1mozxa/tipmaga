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

func BenchmarkConcatSlow(b *testing.B) {
	for i := 0; i < b.N; i++ {
		_ = ConcatSlow(5000)
	}
}

func BenchmarkConcatFast(b *testing.B) {
	for i := 0; i < b.N; i++ {
		_ = ConcatFast(5000)
	}
}
