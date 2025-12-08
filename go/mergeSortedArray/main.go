package main

import (
	"fmt"
	"sort"
)

func main() {
	fmt.Println("Welcome to mergeSortedArray")
	nums1 := []int{1, 2, 3, 0, 0, 0}
	nums2 := []int{2, 5, 6}
	merge(nums1, 3, nums2, 3)
	fmt.Println(nums1) // Output: [1 2 2 3 5 6]
}

func merge(nums1 []int, m int, nums2 []int, n int) {
	k := 0
	for i := 0; i < m+n; i++ {
		if nums1[i] == 0 && k != n {
			nums1[i] = nums2[k]
			k++
		}
	}
	sort.Slice(nums1, func(i, j int) bool {
		return nums1[i] < nums1[j]
	})
}
