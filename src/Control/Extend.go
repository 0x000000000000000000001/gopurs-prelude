package prelude

import "gopurs/output/gopurs_runtime"

// ArrayExtend uses gopurs_runtime for unboxed packed-array dispatch.
func ArrayExtend(f, xsVal gopurs_runtime.Value) gopurs_runtime.Value {
	vals := gopurs_runtime.ArrayValues(xsVal)
	n := len(vals)
	if n == 0 {
		return gopurs_runtime.Array(nil)
	}
	res := make([]gopurs_runtime.Value, n)
	for i := 0; i < n; i++ {
		sub := make([]gopurs_runtime.Value, n-i)
		copy(sub, vals[i:])
		res[i] = gopurs_runtime.Apply(f, gopurs_runtime.Array(sub))
	}
	return gopurs_runtime.Array(res)
}
