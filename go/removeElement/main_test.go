package main

import (
	"sort"
	"testing"
)

func TestRemoveElement(t *testing.T) {
	tests := []struct {
		name         string
		nums         []int
		val          int
		expectedK    int
		expectedNums []int
	}{
		{
			name:         "Example 1: Remove 3 from [3,2,2,3]",
			nums:         []int{3, 2, 2, 3},
			val:          3,
			expectedK:    2,
			expectedNums: []int{2, 2},
		},
		{
			name:         "Example 2: Remove 2 from [0,1,2,2,3,0,4,2]",
			nums:         []int{0, 1, 2, 2, 3, 0, 4, 2},
			val:          2,
			expectedK:    5,
			expectedNums: []int{0, 0, 1, 3, 4},
		},
		{
			name:         "Empty array",
			nums:         []int{},
			val:          1,
			expectedK:    0,
			expectedNums: []int{},
		},
		{
			name:         "No elements to remove",
			nums:         []int{1, 2, 3, 4, 5},
			val:          6,
			expectedK:    5,
			expectedNums: []int{1, 2, 3, 4, 5},
		},
		{
			name:         "All elements should be removed",
			nums:         []int{7, 7, 7, 7},
			val:          7,
			expectedK:    0,
			expectedNums: []int{},
		},
		{
			name:         "Single element - remove",
			nums:         []int{1},
			val:          1,
			expectedK:    0,
			expectedNums: []int{},
		},
		{
			name:         "Single element - keep",
			nums:         []int{1},
			val:          2,
			expectedK:    1,
			expectedNums: []int{1},
		},
		{
			name:         "Remove from beginning",
			nums:         []int{1, 1, 2, 3, 4},
			val:          1,
			expectedK:    3,
			expectedNums: []int{2, 3, 4},
		},
		{
			name:         "Remove from end",
			nums:         []int{1, 2, 3, 4, 4},
			val:          4,
			expectedK:    3,
			expectedNums: []int{1, 2, 3},
		},
		{
			name:         "Remove from middle",
			nums:         []int{1, 2, 5, 5, 3, 4},
			val:          5,
			expectedK:    4,
			expectedNums: []int{1, 2, 3, 4},
		},
		{
			name:         "Alternating pattern",
			nums:         []int{1, 2, 1, 2, 1, 2},
			val:          1,
			expectedK:    3,
			expectedNums: []int{2, 2, 2},
		},
		{
			name:         "All same except one",
			nums:         []int{5, 5, 5, 1, 5, 5},
			val:          5,
			expectedK:    1,
			expectedNums: []int{1},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Make a copy of nums for testing
			numsCopy := make([]int, len(tt.nums))
			copy(numsCopy, tt.nums)

			k := removeElement(numsCopy, tt.val)

			if k != tt.expectedK {
				t.Errorf("removeElement() = %v, want %v", k, tt.expectedK)
			}

			// Sort the first k elements to compare
			sort.Ints(numsCopy[:k])
			sort.Ints(tt.expectedNums)

			// Verify the first k elements match expected
			for i := 0; i < k; i++ {
				if numsCopy[i] != tt.expectedNums[i] {
					t.Errorf("After sorting first k elements, nums[%d] = %v, want %v", i, numsCopy[i], tt.expectedNums[i])
				}
			}
		})
	}
}
