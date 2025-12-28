package reversestring

//func V6(s string) string {
//	runes := []rune(s)
//	i, j := 0, len(runes)-1
//
//	for i < j {
//		runes[i] ^= runes[j]
//		runes[j] ^= runes[i]
//		runes[i] ^= runes[j]
//		i++
//		j--
//	}
//	return string(runes)
//}

//func V6(s string) string {
//	runes := []rune(s)
//	i, j := 0, len(runes)-1
//
//	for i < j {
//		runes[i] ^= runes[j]
//		runes[j] ^= runes[i]
//		runes[i] ^= runes[j]
//		i++
//		j--
//	}
//	return string(runes)
//}

func V6(s string) string {
	runes := []rune(s)

	i, j := 0, len(runes)-1

	for i < j {
		runes[i] ^= runes[j]
		runes[j] ^= runes[i]
		runes[i] ^= runes[j]
		i++
		j--
	}
	return string(runes)
}
