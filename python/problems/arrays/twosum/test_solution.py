"""
Test suite for Two Sum problem using pytest.
Run with: pytest test_solution.py -v
"""

import pytest
from solution import two_sum


class TestTwoSum:
    """Test cases for the two_sum function."""

    def test_basic_case(self):
        """Test basic case with valid solution."""
        nums = [2, 7, 11, 15]
        target = 9
        result = two_sum(nums, target)
        assert result == [0, 1]

    def test_no_solution(self):
        """Test case where no solution exists."""
        nums = [1, 2, 3, 4]
        target = 8
        result = two_sum(nums, target)
        assert result == []

    def test_multiple_solutions_exist(self):
        """Test case where multiple solutions could exist (returns first found)."""
        nums = [3, 2, 4]
        target = 6
        result = two_sum(nums, target)
        assert result == [1, 2]

    def test_minimal_input(self):
        """Test with minimal valid input."""
        nums = [1, 2]
        target = 3
        result = two_sum(nums, target)
        assert result == [0, 1]

    def test_negative_numbers(self):
        """Test with negative numbers."""
        nums = [-1, -2, -3, -4, -5]
        target = -8
        result = two_sum(nums, target)
        assert result == [2, 4]

    def test_with_zeros(self):
        """Test with zero values."""
        nums = [0, 4, 3, 0]
        target = 0
        result = two_sum(nums, target)
        assert result == [0, 3]

    def test_same_element_twice(self):
        """Test that we don't use the same element twice."""
        nums = [3, 3]
        target = 6
        result = two_sum(nums, target)
        assert result == [0, 1]

    def test_large_numbers(self):
        """Test with large numbers."""
        nums = [1000000, 2000000, 3000000]
        target = 3000000
        result = two_sum(nums, target)
        assert result == [0, 1]


@pytest.mark.parametrize("nums,target,expected", [
    ([2, 7, 11, 15], 9, [0, 1]),
    ([3, 2, 4], 6, [1, 2]),
    ([3, 3], 6, [0, 1]),
    ([1, 2], 3, [0, 1]),
    ([1, 2, 3, 4], 8, []),
])
def test_parametrized_cases(nums, target, expected):
    """Parametrized test cases for comprehensive coverage."""
    assert two_sum(nums, target) == expected


if __name__ == "__main__":
    pytest.main([__file__, "-v"])
