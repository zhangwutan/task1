func removeDuplicates(nums []int) int {
    numMap := make(map[int]int, 201)
    cnt := 0


    for _, val := range nums {
        _, isExist := numMap[val]
        if isExist {
            continue
        } else {
            numMap[val] = val
            nums[cnt] = val
            cnt++
        }
    }
    return cnt
}