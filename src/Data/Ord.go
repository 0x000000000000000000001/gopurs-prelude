func OrdBooleanImpl[T any](lt T, eq T, gt T, x bool, y bool) T {
	if !x && y {
		return lt
	} else if x == y {
		return eq
	}
	return gt
}
func OrdIntImpl[T any](lt T, eq T, gt T, x int64, y int64) T {
	if x < y { return lt }
	if x == y { return eq }
	return gt
}
func OrdCharImpl[T any](lt T, eq T, gt T, x string, y string) T {
	if x < y { return lt }
	if x == y { return eq }
	return gt
}
func OrdStringImpl[T any](lt T, eq T, gt T, x string, y string) T {
	if x < y { return lt }
	if x == y { return eq }
	return gt
}
func OrdNumberImpl[T any](lt T, eq T, gt T, x float64, y float64) T {
	if x < y { return lt }
	if x == y { return eq }
	return gt
}
func OrdArrayImpl(f func(interface{}, interface{}) int64, xs []interface{}, ys []interface{}) int64 {
	xlen := len(xs)
	ylen := len(ys)
	for i := 0; i < xlen && i < ylen; i++ {
		o := f(xs[i], ys[i])
		if o != 0 {
			return o
		}
	}
	if xlen == ylen {
		return 0
	} else if xlen > ylen {
		return -1
	} else {
		return 1
	}
}
