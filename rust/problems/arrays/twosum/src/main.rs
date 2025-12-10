use twosum::two_sum;

fn main() {
    println!("Starting Two Sum Tests");
    
    // Basic Test
    let nums = vec![2, 7, 11, 15];
    let target = 9;
    let result = two_sum(nums, target);
    println!("Test 1 - Expected: [0, 1], Got: {:?}", result);
    
    // No Solution Test
    let nums = vec![1, 2, 3, 4];
    let target = 8;
    let result = two_sum(nums, target);
    println!("Test 2 - Expected: [], Got: {:?}", result);
    
    // Multiple Solutions Test
    let nums = vec![3, 2, 4];
    let target = 6;
    let result = two_sum(nums, target);
    println!("Test 3 - Expected: [1, 2], Got: {:?}", result);
    
    println!("All manual tests completed!");
}
