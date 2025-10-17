package main

import (
	"fmt"
	"sort"
)

// containsDuplicateWithMap checks if there are any duplicates in the array using a hash map.
// Time complexity: O(n) because we iterate through the array once.
// Space complexity: O(n) because in the worst case, we store all elements in the hash map.
func containsDuplicateWithMap(nums []int) bool {
	seen := make(map[int]bool)
	for _, num := range nums {
		if seen[num] {
			return true
		}
		seen[num] = true
	}
	return false
}

// containsDuplicateWithSort checks if there are any duplicates in the array by sorting it first.
// Time complexity: O(n log n) because of the sorting step.
// Space complexity: O(1) if the sorting is done in-place (Go's sort is in-place).
func containsDuplicateWithSort(nums []int) bool {
	sort.Ints(nums)
	for i := 0; i < len(nums)-1; i++ {
		if nums[i] == nums[i+1] {
			return true
		}
	}
	return false
}

func main() {
	nums1 := []int{1, 2, 3, 1}
	fmt.Printf("nums1: %v\n", nums1)
	fmt.Println("Contains duplicate (map):", containsDuplicateWithMap(nums1))       // Output: true
	fmt.Println("Contains duplicate (sort):", containsDuplicateWithSort(nums1))       // Output: true

	nums2 := []int{1, 2, 3, 4}
	fmt.Printf("\nnums2: %v\n", nums2)
	fmt.Println("Contains duplicate (map):", containsDuplicateWithMap(nums2))       // Output: false
	// Note: containsDuplicateWithSort will modify the slice, so we create a copy for demonstration
	nums2Copy := make([]int, len(nums2))
	copy(nums2Copy, nums2)
	fmt.Println("Contains duplicate (sort):", containsDuplicateWithSort(nums2Copy)) // Output: false
}
