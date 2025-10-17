package main

import "fmt"

func main() {
	nums := []int{-1, 3, 4, 1}
	fmt.Println("The smallest positive number is:", smallestPositiveNumber(nums))
}

func smallestPositiveNumber(nums []int) int {
	// Need solution with O(n) time complexity
	// and O(1) auxilary space complexity
	// 0 -> -1
	// 2 -> 3
	// 3 -> 4
	// 4 -> 1
	return 0 // Placeholder
}
