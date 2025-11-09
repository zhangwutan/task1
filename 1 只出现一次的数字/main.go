import "fmt"
func singleNumber(nums []int) int {
    numsFlag := make([]int, 60000)
    for _, val := range nums {
        val += 30000
        if numsFlag[val] == 0 {
            numsFlag[val] = 1
        } else {
            numsFlag[val] = 0
        }
    }
    // fmt.Println(numsFlag)
    for index, val := range numsFlag {
        if val != 0 {
            return index - 30000
        }
    }
    return 0xffffffff
}