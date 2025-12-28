package findmn

//Find missing number

func V1(nums []int) int {
	n := len(nums)
	expected := n * (n + 1) / 2

	actual := 0
	for _, v := range nums {
		actual += v
	}

	return expected - actual
}
