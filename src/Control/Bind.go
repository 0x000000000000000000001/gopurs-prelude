package prelude

func ArrayBind[A, B any](arr []A, f func(A) []B) []B {
	result := make([]B, 0, len(arr))
	for _, v := range arr {
		result = append(result, f(v)...)
	}
	return result
}
