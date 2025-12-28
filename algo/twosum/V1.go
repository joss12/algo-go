package twosum

// Two Sum V2 (Hash Map)
//func V1(nums []int, target int) []int {
//	seen := make(map[int]int)
//
//	for i, num := range nums {
//		diff := target - num
//
//		if idx, ok := seen[diff]; ok {
//			return []int{idx, i}
//		}
//		seen[num] = i
//	}
//	return nil
//}

func V1(nums []int, target int) []int {
	seen := make(map[int]int)

	for i, num := range nums {
		diff := target - num

		if idx, ok := seen[diff]; ok {
			return []int{idx, i}
		}
		seen[num] = i
	}
	return nil
}
