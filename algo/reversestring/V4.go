package reversestring

func reverseRecursive(s []rune) string {
	if len(s) == 0 {
		return ""
	}
	return reverseRecursive(s[1:]) + string(s[0])
}

func ReverseString(s string) string {
	return reverseRecursive([]rune(s))
}
