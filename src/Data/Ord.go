import "gopurs/output/gopurs_runtime"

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
func OrdArrayImpl(f gopurs_runtime.Value, xsVal gopurs_runtime.Value, ysVal gopurs_runtime.Value) int64 {
	xlen := gopurs_runtime.ArrayLength(xsVal)
	ylen := gopurs_runtime.ArrayLength(ysVal)
	limit := xlen
	if ylen < limit {
		limit = ylen
	}
	if xsVal.Type == gopurs_runtime.TypeArray && ysVal.Type == gopurs_runtime.TypeArray {
		xs := gopurs_runtime.ValueSlice(xsVal)
		ys := gopurs_runtime.ValueSlice(ysVal)
		for i := 0; i < limit; i++ {
			if o := gopurs_runtime.Apply2(f, xs[i], ys[i]).IntVal; o != 0 {
				return o
			}
		}
	} else {
		for i := 0; i < limit; i++ {
			if o := gopurs_runtime.Apply2(f, gopurs_runtime.ArrayAccess(xsVal, i), gopurs_runtime.ArrayAccess(ysVal, i)).IntVal; o != 0 {
				return o
			}
		}
	}
	if xlen == ylen {
		return 0
	} else if xlen > ylen {
		return -1
	}
	return 1
}
