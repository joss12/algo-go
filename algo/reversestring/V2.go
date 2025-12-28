package reversestring

//func V2(s string) string {
//	b := []byte(s)
//	left, right := 0, len(b)-1
//
//	for left < right {
//		b[left], b[right] = b[right], b[left]
//		left++
//		right--
//	}
//	return string(b)
//}

//func V2(s string) string {
//	b := []byte(s)
//	left, right := 0, len(b)-1
//
//	for left < right {
//		b[left], b[right] = b[right], b[left]
//		left++
//		right--
//
//	}
//	return string(b)
//}

//func V2(s string) string {
//	b := []byte(s)
//	left, right := 0, len(b)-1
//
//	for left < right {
//		b[left], b[right] = b[right], b[left]
//		left++
//		right--
//	}
//	return string(b)
//}

//func V2(s string) string {
//	b := []byte(s)
//	left, right := 0, len(b)-1
//
//	for left < right {
//		b[left], b[right] = b[right], b[left]
//		left++
//		right--
//	}
//	return string(b)
//}

//func V2(s string) string {
//	b := []byte(s)
//	left, right := 0, len(b)-1
//
//	for left < right {
//		b[left], b[right] = b[right], b[left]
//		left++
//		right--
//	}
//	return string(b)
//}

//func V2(s string) string {
//	b := []byte(s)
//	left, right := 0, len(b)-1
//
//	for left < right {
//		b[left], b[right] = b[right], b[left]
//		left++
//		right--
//	}
//	return string(b)
//}

func V2(s string) string {
	b := []byte(s)
	left, right := 0, len(b)-1

	for left < right {
		b[left], b[right] = b[right], b[left]
		left++
		right--
	}
	return string(b)
}
