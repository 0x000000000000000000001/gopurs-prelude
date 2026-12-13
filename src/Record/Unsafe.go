package recordunsafe

import "gopurs/output/gopurs_runtime"

// Open-row dynamic record operations require gopurs_runtime record primitives.
func UnsafeHas(label string, v gopurs_runtime.Value) bool {
	m := gopurs_runtime.RecordToMap(v)
	_, ok := m[label]
	return ok
}

func UnsafeGet(label string, v gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.RecordGet(v, label)
}

func UnsafeSet(label string, val, v gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.RecordSet(v, label, val)
}

func UnsafeDelete(label string, v gopurs_runtime.Value) gopurs_runtime.Value {
	m := gopurs_runtime.RecordToMap(v)
	newMap := make(map[string]gopurs_runtime.Value, len(m))
	for k, val := range m {
		if k != label {
			newMap[k] = val
		}
	}
	return gopurs_runtime.Record(newMap)
}
