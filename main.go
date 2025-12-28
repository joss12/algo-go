package main

import (
	"fmt"

	findmn "github.com/drills-golang/algo/findMN"
	fizzibuzz "github.com/drills-golang/algo/fizziBuzz"
	"github.com/drills-golang/algo/reversestring"
	"github.com/drills-golang/algo/twosum"
	validp "github.com/drills-golang/algo/validP"
)

//func twosum(nums []int, target int) []int {
//	seen := make(map[int]int)
//
//	for i, num := range nums {
//		diff := target - num
//		if idx, ok := seen[diff]; ok {
//			return []int{idx, i}
//		}
//		seen[num] = i
//	}
//	return nil
//}

//func reverseString(s string) string {
//	runes := []rune(s)
//	left, right := 0, len(runes)-1

//	for left < right {
//		runes[left], runes[right] = runes[right], runes[left]
//		left++
//		right--
//	}
//	return string(runes)
//}

//func isValid(s string) bool {
//	stack := []rune{}
//	pairs := map[rune]rune{
//		')': '(',
//		']': '[',
//		'}': '{',
//	}
//
//	for _, ch := range s {
//		if ch == '(' || ch == '[' || ch == '{' {
//			stack = append(stack, ch)
//		} else {
//			if len(stack) == 0 {
//				return false
//			}
//			top := stack[len(stack)-1]
//			stack = stack[:len(stack)-1]
//
//			if pairs[ch] != top {
//				return false
//			}
//		}
//	}
//	return len(stack) == 0
//}

//func fizzBuzz(n int) []string {
//	result := make([]string, n)
//
//	for i := 1; i <= n; i++ {
//		switch {
//		case i%5 == 0:
//			result[i-1] = "FizzBuzz"
//		case i%3 == 0:
//			result[i-1] = "Fizz"
//		case i%5 == 0:
//			result[i-1] = "Buzz"
//
//		default:
//			result[i-1] = fmt.Sprintf("%d", i)
//		}
//	}
//	return result
//}

func missingNumber(nums []int) int {
	n := len(nums)
	expected := n * (n + 1) / 2

	actual := 0
	for _, v := range nums {
		actual += v
	}
	return expected - actual
}

func main() {

	//real version
	//nums := []int{2, 7, 11, 15}
	//target := 9
	//fmt.Println(twosum(nums, target))

	nums := []int{2, 7, 11, 15}
	target := 9
	fmt.Println("TwoSum Version 1", twosum.V1(nums, target))
	fmt.Println("TwoSum Version 2", twosum.V2(nums, target))
	fmt.Println("TwoSum Version 3", twosum.V3(nums, target))
	fmt.Println("TwoSum Version 4", twosum.V4(nums, target))

	//fmt.Println(reverseString("hello"))
	//fmt.Println(reverseString("Bonjour"))

	fmt.Println("Reverse string version 1", reversestring.V1("hello"))
	fmt.Println("Reverse string version 2", reversestring.V1("Bonjour"))
	fmt.Println("Reverse string version 3", reversestring.V2("Good Morning"))
	fmt.Println("Reverse string version 3", reversestring.V3("Holla"))
	fmt.Println("Reverse string version 4", reversestring.ReverseString("Holla"))
	fmt.Println("Reverse string version 5", reversestring.V5("BuanosDias"))
	fmt.Println("Reverse string version 6", reversestring.V6("Namastay"))

	//fmt.Println(isValid("()[]{}"))
	//fmt.Println(isValid("(]"))
	//fmt.Println(isValid("([{}])"))

	fmt.Println(validp.IsValid("()[]{}"))
	fmt.Println(validp.IsValid("(]"))
	fmt.Println(validp.IsValid("([{}])"))

	//fmt.Println(fizzBuzz(15))
	fmt.Println(fizzibuzz.V1(15))

	// fmt.Println(missingNumber([]int{3, 0, 1}))
	// fmt.Println(missingNumber([]int{0, 1}))

	fmt.Println(findmn.V1([]int{3, 0, 1}))
	fmt.Println(findmn.V1([]int{0, 1}))
}
