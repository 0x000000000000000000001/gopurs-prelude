package prelude

func IntSub(x, y int64) int64 {
	return int64(int32(x - y))
}

func NumSub(x, y float64) float64 {
	return x - y
}
