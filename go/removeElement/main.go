package main

import "fmt"

func main() {
	// Example 1
	nums1 := []int{3, 2, 2, 3}
	val1 := 3
	k1 := removeElement(nums1, val1)
	fmt.Printf("Example 1: k = %d, nums = %v\n", k1, nums1[:k1])

	// Example 2
	nums2 := []int{0, 1, 2, 2, 3, 0, 4, 2}
	val2 := 2
	k2 := removeElement(nums2, val2)
	fmt.Printf("Example 2: k = %d, nums = %v\n", k2, nums2[:k2])

	// Additional test
	nums3 := []int{1, 2, 3, 4, 5}
	val3 := 6
	k3 := removeElement(nums3, val3)
	fmt.Printf("No removal: k = %d, nums = %v\n", k3, nums3[:k3])
}

// Helper function to remove all instances of val in nums in-place
// can use a simple two-pointer approach, since we don't need to maintain track of the end elements
func removeElement(nums []int, val int) int {
	i := 0
	for _, num := range nums {
		if num != val {
			nums[i] = num
			i++
		}
	}
	return i
}
