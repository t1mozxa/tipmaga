package mathx

import "errors"

// ErrDivideByZero — ошибка деления на ноль (sentinel для assert.ErrorIs).
var ErrDivideByZero = errors.New("divide by zero")

// Sum возвращает сумму двух чисел.
func Sum(a, b int) int { return a + b }

// Divide возвращает частное a/b или ошибку при b == 0.
func Divide(a, b int) (int, error) {
	if b == 0 {
		return 0, ErrDivideByZero
	}
	return a / b, nil
}

// MustPositive возвращает n, если n > 0, иначе паникует (для теста паник).
func MustPositive(n int) int {
	if n <= 0 {
		panic("mathx: n must be positive")
	}
	return n
}
