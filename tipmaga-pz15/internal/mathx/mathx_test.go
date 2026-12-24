package mathx

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestSum_Table — табличный тест на Sum (чистый testing + t.Run).
func TestSum_Table(t *testing.T) {
	cases := []struct {
		name string
		a, b int
		want int
	}{
		{"positive", 2, 3, 5},
		{"with negative", 10, -5, 5},
		{"zeros", 0, 0, 0},
		{"both negative", -7, -3, -10},
		{"commutative", 3, 2, 5},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := Sum(c.a, c.b)
			if got != c.want {
				t.Fatalf("Sum(%d,%d)=%d; want %d", c.a, c.b, got, c.want)
			}
		})
	}
}

// TestDivide_OkAndError — успех и ошибка деления (testify).
func TestDivide_OkAndError(t *testing.T) {
	got, err := Divide(10, 2)
	require.NoError(t, err)
	assert.Equal(t, 5, got)

	neg, err := Divide(-9, 3)
	require.NoError(t, err)
	assert.Equal(t, -3, neg)

	zero, err := Divide(10, 0)
	require.Error(t, err)
	assert.ErrorIs(t, err, ErrDivideByZero)
	assert.Equal(t, 0, zero)
}

// TestDivide_Table — табличный тест с wantErr.
func TestDivide_Table(t *testing.T) {
	tests := []struct {
		name    string
		a, b    int
		want    int
		wantErr bool
	}{
		{"ok", 6, 3, 2, false},
		{"ok negative", -6, 3, -2, false},
		{"zero numerator", 0, 5, 0, false},
		{"zero denominator", 6, 0, 0, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Divide(tt.a, tt.b)
			if tt.wantErr {
				require.Error(t, err)
				assert.ErrorIs(t, err, ErrDivideByZero)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tt.want, got)
		})
	}
}

// TestMustPositive_Panics — тест паники (задание со звёздочкой).
func TestMustPositive_Panics(t *testing.T) {
	assert.Panics(t, func() { MustPositive(0) })
	assert.Panics(t, func() { MustPositive(-1) })
	assert.NotPanics(t, func() { MustPositive(5) })
	assert.Equal(t, 5, MustPositive(5))
}

// BenchmarkSum — бенчмарк (задание со звёздочкой).
func BenchmarkSum(b *testing.B) {
	for i := 0; i < b.N; i++ {
		_ = Sum(123, 456)
	}
}
