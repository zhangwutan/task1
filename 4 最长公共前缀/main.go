func longestCommonPrefix(strs []string) string {
    resultIndex := 0
    strNum := len(strs)
    for index := 0; index <= 200; index++ {
        if index >= len(strs[0]) {
            return strs[0][:resultIndex]
        }

        tmpChar := strs[0][index]
        for strIndex := 1; strIndex < strNum; strIndex++ {
            if index >= len(strs[strIndex]) {
                return strs[0][:resultIndex]
            }

            if tmpChar != strs[strIndex][index] {
                return strs[0][:resultIndex]
            }
        }
        resultIndex++
    }
    return strs[0][:resultIndex]
}