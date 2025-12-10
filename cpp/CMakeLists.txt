cmake_minimum_required(VERSION 3.14)
project(AlgorithmsAndDataStructures_CPP)

# Set C++ standard
set(CMAKE_CXX_STANDARD 17)
set(CMAKE_CXX_STANDARD_REQUIRED ON)
set(CMAKE_CXX_EXTENSIONS OFF)

# Compiler flags
set(CMAKE_CXX_FLAGS "${CMAKE_CXX_FLAGS} -Wall -Wextra -O2")
set(CMAKE_CXX_FLAGS_DEBUG "${CMAKE_CXX_FLAGS_DEBUG} -g -DDEBUG")

# Include FetchContent for downloading GoogleTest
include(FetchContent)
FetchContent_Declare(
  googletest
  GIT_REPOSITORY https://github.com/google/googletest.git
  GIT_TAG release-1.12.1
)
# For Windows: Prevent overriding the parent project's compiler/linker settings
set(gtest_force_shared_crt ON CACHE BOOL "" FORCE)
FetchContent_MakeAvailable(googletest)

# Enable testing
enable_testing()

# Function to add a solution
function(add_solution category problem_name)
    set(TARGET_NAME ${category}_${problem_name})
    set(SOURCE_DIR ${CMAKE_CURRENT_SOURCE_DIR}/problems/${category}/${problem_name})
    
    # Add executable
    add_executable(${TARGET_NAME} ${SOURCE_DIR}/solution.cpp)
    
    # Add test
    add_test(NAME ${TARGET_NAME}_test COMMAND ${TARGET_NAME})
endfunction()

# Add all solutions
# Arrays
add_solution(arrays twosum)

# Add more solutions as they are created
# add_solution(arrays merge_sorted_array)
# add_solution(trees binary_tree_inorder)
# etc.

# Print build configuration
message(STATUS "C++ Standard: ${CMAKE_CXX_STANDARD}")
message(STATUS "Build Type: ${CMAKE_BUILD_TYPE}")
