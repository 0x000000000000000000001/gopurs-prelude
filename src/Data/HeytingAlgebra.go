package prelude

func BoolConj(b1, b2 bool) bool {
	return b1 && b2
}

func BoolDisj(b1, b2 bool) bool {
	return b1 || b2
}

func BoolNot(b bool) bool {
	return !b
}
