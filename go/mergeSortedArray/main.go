package main

import "fmt"

func main() {
	fmt.Println("Welcome to mergeSortedArray")
	nums1 := []int{1, 2, 3, 0, 0, 0}
	nums2 := []int{2, 5, 6}
	merge(nums1, 3, nums2, 3)
	fmt.Println(nums1) // Output: [1 2 2 3 5 6]
}

func merge(nums1 []int, m int, nums2 []int, n int) {

}
