package prelude

import (
	"gopurs/output/gopurs_runtime"
	"math"
	"strconv"
	"strings"
	"unsafe"
)

func ShowIntImpl(n int64) string {
	return strconv.FormatInt(n, 10)
}

func ShowNumberImpl(n float64) string {
	if n == 0 {
		// JavaScript Number#toString renders both signed zeros as "0".
		return "0.0"
	} else if math.IsNaN(n) {
		return "NaN"
	} else if math.IsInf(n, 1) {
		return "Infinity"
	} else if math.IsInf(n, -1) {
		return "-Infinity"
	}

	absN := math.Abs(n)
	if absN >= 1e21 || absN < 1e-6 {
		// Keep the shortest round-tripping digits, with JS notation thresholds
		// and an unpadded exponent (Go's e-07 becomes JavaScript's e-7).
		var buf [32]byte
		b := strconv.AppendFloat(buf[:0], n, 'e', -1, 64)
		str := string(b)
		exponent := strings.IndexByte(str, 'e')
		return str[:exponent+2] + strings.TrimLeft(str[exponent+2:], "0")
	}

	var buf [32]byte
	b := strconv.AppendFloat(buf[:0], n, 'f', -1, 64)
	hasDot := false
	for _, c := range b {
		if c == '.' {
			hasDot = true
			break
		}
	}
	if !hasDot {
		b = append(b, '.', '0')
	}
	return string(b)
}

func ShowCharImpl(c string) string {
	return "'" + c + "'"
}

func ShowStringImpl(s string) string {
	// Fast path for ASCII strings with standard Go/JS escapes (\n, \r, \t, \\, \").
	// Falls back to strconv.Quote on any other control or non-ASCII byte so output
	// stays 100% identical to fmt.Sprintf("%q", s).
	extra := 2
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c >= 0x20 && c < 0x7f {
			if c == '"' || c == '\\' {
				extra++
			}
		} else if c == '\n' || c == '\r' || c == '\t' {
			extra++
		} else {
			return strconv.Quote(s)
		}
	}
	buf := make([]byte, 0, len(s)+extra)
	buf = append(buf, '"')
	start := 0
	for i := 0; i < len(s); i++ {
		var esc byte
		switch s[i] {
		case '"':
			esc = '"'
		case '\\':
			esc = '\\'
		case '\n':
			esc = 'n'
		case '\r':
			esc = 'r'
		case '\t':
			esc = 't'
		default:
			continue
		}
		if i > start {
			buf = append(buf, s[start:i]...)
		}
		buf = append(buf, '\\', esc)
		start = i + 1
	}
	if start < len(s) {
		buf = append(buf, s[start:]...)
	}
	buf = append(buf, '"')
	return unsafe.String(unsafe.SliceData(buf), len(buf))
}

// ShowArrayImpl uses gopurs_runtime for unboxed packed-array dispatch.
func ShowArrayImpl(f, xsVal gopurs_runtime.Value) string {
	n := gopurs_runtime.ArrayLength(xsVal)
	if n == 0 {
		return "[]"
	}
	var b strings.Builder
	b.WriteByte('[')
	if xsVal.Type == gopurs_runtime.TypeArray {
		xs := gopurs_runtime.ValueSlice(xsVal)
		for i, v := range xs {
			if i > 0 {
				b.WriteByte(',')
			}
			b.WriteString(gopurs_runtime.Apply(f, v).StrVal())
		}
	} else {
		for i := 0; i < n; i++ {
			if i > 0 {
				b.WriteByte(',')
			}
			b.WriteString(gopurs_runtime.Apply(f, gopurs_runtime.ArrayAccess(xsVal, i)).StrVal())
		}
	}
	b.WriteByte(']')
	return b.String()
}
