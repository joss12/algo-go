package reversestring

//func V5(s string) string {
//	runes := []rune(s)
//	ch := make(chan rune, len(runes))
//	go func() {
//		for i := len(runes) - 1; i >= 0; i-- {
//			ch <- runes[i]
//		}
//		close(ch)
//	}()
//
//	result := make([]rune, 0, len(runes))
//	for r := range ch {
//		result = append(result, r)
//	}
//	return string(result)
//}

//func V5(s string) string {
//	runes := []rune(s)
//	ch := make(chan rune, len(runes))
//	go func() {
//		for i := len(runes) - 1; i >= 0; i-- {
//			ch <- runes[i]
//		}
//		close(ch)
//	}()
//
//	result := make([]rune, 0, len(runes))
//	for r := range ch {
//		result = append(result, r)
//	}
//	return string(result)
//}

//func V5(s string) string {
//	runes := []rune(s)
//	ch := make(chan rune, len(runes))
//	go func() {
//		for i := len(runes) - 1; i >= 0; i-- {
//			ch <- runes[i]
//		}
//		close(ch)
//	}()
//
//	result := make([]rune, 0, len(runes))
//	for r := range ch {
//		result = append(result, r)
//	}
//	return string(result)
//}

//func V5(s string) string {
//	runes := []rune(s)
//	ch := make(chan rune, len(runes))
//	go func() {
//		for i := len(runes) - 1; i >= 0; i-- {
//			ch <- runes[i]
//		}
//		close(ch)
//	}()
//
//	result := make([]rune, 0, len(runes))
//	for r := range ch {
//		result = append(result, r)
//	}
//	return string(result)
//}

//func V5(s string) string {
//	runes := []rune(s)
//	ch := make(chan rune, len(runes))
//	go func() {
//		for i := len(runes) - 1; i >= 0; i-- {
//			ch <- runes[i]
//		}
//		close(ch)
//	}()
//
//	result := make([]rune, 0, len(runes))
//	for r := range ch {
//		result = append(result, r)
//	}
//	return string(result)
//}

func V5(s string) string {
	runes := []rune(s)
	ch := make(chan rune, len(runes))
	go func() {
		for i := len(runes) - 1; i >= 0; i-- {
			ch <- runes[i]
		}
		close(ch)
	}()

	result := make([]rune, 0, len(runes))
	for r := range ch {
		result = append(result, r)
	}
	return string(result)
}
