func twoSum(nums []int, target int) []int {
    for i, valI := range nums {
        for j, valJ := range nums[i+1:] {
            if valI + valJ == target {
                return []int{i, j + i + 1}
            }
        }
    }
    return []int{}
}