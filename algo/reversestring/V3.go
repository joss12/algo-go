package reversestring

import "strings"

//func V3(s string) string {
//	runes := []rune(s)
//	var b strings.Builder
//	b.Grow(len(runes))
//
//	for i := len(runes) - 1; i >= 0; i-- {
//		b.WriteRune(runes[i])
//	}
//
//	return b.String()
//}

//func V3(s string) string {
//	runes := []rune(s)
//	var b strings.Builder
//	b.Grow(len(runes))
//
//	for i := len(runes) - 1; i >= 0; i-- {
//		b.WriteRune(runes[i])
//	}
//	return b.String()
//}

//func V3(s string) string {
//	runes := []rune(s)
//	var b strings.Builder
//	b.Grow(len(runes))
//
//	for i := len(runes) - 1; i >= 0; i-- {
//		b.WriteRune(runes[i])
//	}
//	return b.String()
//}

//func V3(s string) string {
//	runes := []rune(s)
//	var b strings.Builder
//	b.Grow(len(runes))
//
//	for i := len(runes) - 1; i >= 0; i-- {
//		b.WriteRune(runes[i])
//	}
//	return b.String()
//}

//func V3(s string) string {
//	runes := []rune(s)
//	var b strings.Builder
//	b.Grow(len(runes))
//
//	for i := len(runes) - 1; i >= 0; i-- {
//		b.WriteRune(runes[i])
//	}
//	return b.String()
//}

///func V3(s string) string {
///	runes := []rune(s)
///	var b strings.Builder
///	b.Grow(len(runes))
///
///	for i := len(runes) - 1; i >= 0; i-- {
///		b.WriteRune(runes[i])
///	}
///	return b.String()
///}

func V3(s string) string {
	runes := []rune(s)
	var b strings.Builder
	b.Grow(len(runes))

	for i := len(runes) - 1; i >= 0; i-- {
		b.WriteRune(runes[i])
	}
	return b.String()
}
