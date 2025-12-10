import org.junit.jupiter.api.Test;
import org.junit.jupiter.api.DisplayName;
import org.junit.jupiter.params.ParameterizedTest;
import org.junit.jupiter.params.provider.Arguments;
import org.junit.jupiter.params.provider.MethodSource;

import java.util.stream.Stream;

import static org.junit.jupiter.api.Assertions.*;

/**
 * JUnit 5 test suite for Two Sum problem.
 * Run with: javac -cp .:junit-platform-console-standalone.jar *.java
 *           java -jar junit-platform-console-standalone.jar --class-path . --scan-class-path
 */
public class SolutionTest {

    @Test
    @DisplayName("Basic case with valid solution")
    void testBasicCase() {
        int[] nums = {2, 7, 11, 15};
        int target = 9;
        int[] result = Solution.twoSum(nums, target);
        assertArrayEquals(new int[]{0, 1}, result);
    }

    @Test
    @DisplayName("No solution exists")
    void testNoSolution() {
        int[] nums = {1, 2, 3, 4};
        int target = 8;
        int[] result = Solution.twoSum(nums, target);
        assertArrayEquals(new int[]{}, result);
    }

    @Test
    @DisplayName("Multiple solutions exist (returns first found)")
    void testMultipleSolutions() {
        int[] nums = {3, 2, 4};
        int target = 6;
        int[] result = Solution.twoSum(nums, target);
        assertArrayEquals(new int[]{1, 2}, result);
    }

    @Test
    @DisplayName("Minimal valid input")
    void testMinimalInput() {
        int[] nums = {1, 2};
        int target = 3;
        int[] result = Solution.twoSum(nums, target);
        assertArrayEquals(new int[]{0, 1}, result);
    }

    @Test
    @DisplayName("Test with negative numbers")
    void testNegativeNumbers() {
        int[] nums = {-1, -2, -3, -4, -5};
        int target = -8;
        int[] result = Solution.twoSum(nums, target);
        assertArrayEquals(new int[]{2, 4}, result);
    }

    @Test
    @DisplayName("Test with zero values")
    void testWithZeros() {
        int[] nums = {0, 4, 3, 0};
        int target = 0;
        int[] result = Solution.twoSum(nums, target);
        assertArrayEquals(new int[]{0, 3}, result);
    }

    @Test
    @DisplayName("Same element used twice")
    void testSameElementTwice() {
        int[] nums = {3, 3};
        int target = 6;
        int[] result = Solution.twoSum(nums, target);
        assertArrayEquals(new int[]{0, 1}, result);
    }

    @Test
    @DisplayName("Test with large numbers")
    void testLargeNumbers() {
        int[] nums = {1000000, 2000000, 3000000};
        int target = 3000000;
        int[] result = Solution.twoSum(nums, target);
        assertArrayEquals(new int[]{0, 1}, result);
    }

    @ParameterizedTest(name = "nums={0}, target={1}, expected={2}")
    @MethodSource("provideTwoSumTestCases")
    @DisplayName("Parameterized test cases")
    void testParameterizedCases(int[] nums, int target, int[] expected) {
        int[] result = Solution.twoSum(nums, target);
        assertArrayEquals(expected, result);
    }

    private static Stream<Arguments> provideTwoSumTestCases() {
        return Stream.of(
            Arguments.of(new int[]{2, 7, 11, 15}, 9, new int[]{0, 1}),
            Arguments.of(new int[]{3, 2, 4}, 6, new int[]{1, 2}),
            Arguments.of(new int[]{3, 3}, 6, new int[]{0, 1}),
            Arguments.of(new int[]{1, 2}, 3, new int[]{0, 1}),
            Arguments.of(new int[]{1, 2, 3, 4}, 8, new int[]{})
        );
    }
}
