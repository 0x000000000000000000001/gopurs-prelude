package prelude

import "gopurs/output/gopurs_runtime"

// ArrayApply uses gopurs_runtime for unboxed packed-array dispatch.
func ArrayApply(fsVal, xsVal gopurs_runtime.Value) gopurs_runtime.Value {
	fn := gopurs_runtime.ArrayLength(fsVal)
	xn := gopurs_runtime.ArrayLength(xsVal)
	if fn == 0 || xn == 0 {
		return gopurs_runtime.Array(nil)
	}
	fs := gopurs_runtime.ArrayValues(fsVal)
	result := make([]gopurs_runtime.Value, 0, fn*xn)
	if xsVal.Type == gopurs_runtime.TypeArray {
		xs := gopurs_runtime.ValueSlice(xsVal)
		for _, f := range fs {
			for _, x := range xs {
				result = append(result, gopurs_runtime.Apply(f, x))
			}
		}
	} else {
		for _, f := range fs {
			for i := 0; i < xn; i++ {
				result = append(result, gopurs_runtime.Apply(f, gopurs_runtime.ArrayAccess(xsVal, i)))
			}
		}
	}
	return gopurs_runtime.Array(result)
}
