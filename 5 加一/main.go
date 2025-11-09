func plusOne(digits []int) []int {
    addFlag := true
    for i := len(digits) - 1; i >= 0; i-- {
        if !addFlag {
            break
        }
        val := digits[i]
        if val == 9 {
            val = 0
            addFlag = true
        } else {
            val++
            addFlag = false
        }
        digits[i] = val
    }
    if addFlag {
        return append([]int{1}, digits...)
    } else {
        return digits
    }
}