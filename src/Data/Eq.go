package prelude

func EqBooleanImpl(r1, r2 bool) bool {
	return r1 == r2
}

func EqIntImpl(r1, r2 int64) bool {
	return r1 == r2
}

func EqNumberImpl(r1, r2 float64) bool {
	return r1 == r2
}

func EqCharImpl(r1, r2 string) bool {
	return r1 == r2
}

func EqStringImpl(r1, r2 string) bool {
	return r1 == r2
}

func EqArrayImpl[T any](f func(T, T) bool, xs, ys []T) bool {
	if len(xs) != len(ys) {
		return false
	}
	for i := range xs {
		if !f(xs[i], ys[i]) {
			return false
		}
	}
	return true
}
