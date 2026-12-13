package prelude

// ConcatString concatenates PureScript UTF-16 strings in their canonical WTF-8
// representation, merging a trailing high surrogate and leading low surrogate
// at the join while preserving all other bytes.
func ConcatString(left, right string) string {
	n := len(left)
	if n >= 3 && len(right) >= 3 &&
		left[n-3] == 0xed && left[n-2]&0xf0 == 0xa0 && left[n-1]&0xc0 == 0x80 &&
		right[0] == 0xed && right[1]&0xf0 == 0xb0 && right[2]&0xc0 == 0x80 {
		high := rune(left[n-2]&0x0f)<<6 | rune(left[n-1]&0x3f)
		low := rune(right[1]&0x0f)<<6 | rune(right[2]&0x3f)
		return left[:n-3] + string(0x10000+(high<<10)+low) + right[3:]
	}
	return left + right
}

func ConcatArray[T any](xs, ys []T) []T {
	if len(xs) == 0 {
		return ys
	}
	if len(ys) == 0 {
		return xs
	}
	res := make([]T, 0, len(xs)+len(ys))
	res = append(res, xs...)
	res = append(res, ys...)
	return res
}
