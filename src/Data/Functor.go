import "gopurs/output/gopurs_runtime"

func ArrayMap(f gopurs_runtime.Value, xsVal gopurs_runtime.Value) gopurs_runtime.Value {
	n := gopurs_runtime.ArrayLength(xsVal)
	if n == 0 {
		return gopurs_runtime.Array(nil)
	}
	result := make([]gopurs_runtime.Value, n)
	if xsVal.Type == gopurs_runtime.TypeArray {
		xs := gopurs_runtime.ValueSlice(xsVal)
		for i, v := range xs {
			result[i] = gopurs_runtime.Apply(f, v)
		}
	} else {
		for i := 0; i < n; i++ {
			result[i] = gopurs_runtime.Apply(f, gopurs_runtime.ArrayAccess(xsVal, i))
		}
	}
	return gopurs_runtime.Array(result)
}
