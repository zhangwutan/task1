import "strconv"
func isPalindrome(x int) bool {
    numStr := strconv.Itoa(x)
    numLen := len(numStr)

    for i := 0; i < numLen / 2; i++ {
        if numStr[i] != numStr[numLen - 1 - i] {
            return false
        }
    }
    return true
}
