package twosum

//Two Sum V3 (Two Pointer)

//type pair struct {
//	val int
//	idx int
//}
//
//func V3(nums []int, target int) []int {
//	pairs := make([]pair, len(nums))
//	for i, v := range nums {
//		pairs[i] = pair{v, i}
//	}
//
//	// simple sort (kept manual for clarify)
//	for i := range pairs {
//		for j := i + 1; j < len(pairs); j++ {
//			if pairs[i].val > pairs[j].val {
//				pairs[i], pairs[j] = pairs[j], pairs[i]
//			}
//		}
//	}
//
//	l, r := 0, len(pairs)-1
//	for l < r {
//		sum := pairs[l].val + pairs[r].val
//		if sum == target {
//			return []int{pairs[l].idx, pairs[r].idx}
//		}
//		if sum < target {
//			l++
//		} else {
//			r--
//		}
//	}
//	return nil
//}
//

type pair struct {
	val int
	idx int
}

func V3(nums []int, target int) []int {
	pairs := make([]pair, len(nums))
	for i, v := range nums {
		pairs[i] = pair{v, i}
	}

	// simple sort (kept manual for interview clarify)
	for i := range pairs {
		for j := i + 1; j < len(pairs); j++ {
			if pairs[i].val > pairs[j].val {
				pairs[i], pairs[j] = pairs[j], pairs[i]
			}
		}
	}

	l, r := 0, len(pairs)-1
	for l < r {
		sum := pairs[l].val + pairs[r].val
		if sum == target {
			return []int{pairs[l].idx, pairs[r].idx}
		}
		if sum < target {
			l++
		} else {
			r--
		}
	}
	return nil
}
