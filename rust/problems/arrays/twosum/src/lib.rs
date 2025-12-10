use std::collections::HashMap;

/// Two Sum
/// 
/// Given an array of integers nums and an integer target, return indices of the
/// two numbers such that they add up to target.
/// 
/// You may assume that each input would have exactly one solution, and you may not
/// use the same element twice.
/// 
/// Time Complexity: O(n)
/// Space Complexity: O(n)
pub fn two_sum(nums: Vec<i32>, target: i32) -> Vec<i32> {
    println!("Beginning Two Sum Invocation");
    let mut num_map: HashMap<i32, i32> = HashMap::new();
    
    for (i, &num) in nums.iter().enumerate() {
        let complement = target - num;
        
        if let Some(&complement_index) = num_map.get(&complement) {
            return vec![complement_index, i as i32];
        }
        
        num_map.insert(num, i as i32);
    }
    
    vec![]
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn test_basic_case() {
        let nums = vec![2, 7, 11, 15];
        let target = 9;
        let result = two_sum(nums, target);
        assert_eq!(result, vec![0, 1]);
        println!("BasicTest passed");
    }

    #[test]
    fn test_no_solution() {
        let nums = vec![1, 2, 3, 4];
        let target = 8;
        let result = two_sum(nums, target);
        assert_eq!(result, vec![]);
        println!("NoSolution passed");
    }

    #[test]
    fn test_multiple_solutions() {
        let nums = vec![3, 2, 4];
        let target = 6;
        let result = two_sum(nums, target);
        assert_eq!(result, vec![1, 2]);
        println!("MultipleSolutions passed");
    }

    #[test]
    fn test_minimal_input() {
        let nums = vec![1, 2];
        let target = 3;
        let result = two_sum(nums, target);
        assert_eq!(result, vec![0, 1]);
        println!("MinimalInput passed");
    }

    #[test]
    fn test_negative_numbers() {
        let nums = vec![-1, -2, -3, -4, -5];
        let target = -8;
        let result = two_sum(nums, target);
        assert_eq!(result, vec![2, 4]);
        println!("NegativeNumbers passed");
    }

    #[test]
    fn test_with_zeros() {
        let nums = vec![0, 4, 3, 0];
        let target = 0;
        let result = two_sum(nums, target);
        assert_eq!(result, vec![0, 3]);
        println!("WithZeros passed");
    }

    #[test]
    fn test_same_element_twice() {
        let nums = vec![3, 3];
        let target = 6;
        let result = two_sum(nums, target);
        assert_eq!(result, vec![0, 1]);
        println!("SameElementTwice passed");
    }

    #[test]
    fn test_large_numbers() {
        let nums = vec![1000000, 2000000, 3000000];
        let target = 3000000;
        let result = two_sum(nums, target);
        assert_eq!(result, vec![0, 1]);
        println!("LargeNumbers passed");
    }
}
