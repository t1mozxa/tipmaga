package stringsx

// Clip обрезает строку s до max байт.
// Если max < 0 — считаем 0. Если len(s) <= max — возвращаем s как есть.
func Clip(s string, max int) string {
	if max < 0 {
		max = 0
	}
	if len(s) <= max {
		return s
	}
	return s[:max]
}
