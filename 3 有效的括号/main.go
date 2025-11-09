func isValid(s string) bool {
    buf := make([]byte, 0, 10000)
    for _, val := range s {
        buf = append(buf, byte(val))
        if len(buf) >= 2 {
            checkVal0 := buf[len(buf) - 2]
            checkVal1 := buf[len(buf) - 1]
            if ((checkVal0 == byte('(') && checkVal1 == byte(')')) ||
                (checkVal0 == byte('[') && checkVal1 == byte(']')) ||
                (checkVal0 == byte('{') && checkVal1 == byte('}'))) {
                    buf = buf[:len(buf) - 2]
                }
        }
    }
    if len(buf) == 0 {
        return true
    }
    return false
}