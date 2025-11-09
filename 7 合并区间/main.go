import "fmt"
import "sort"

type MySlice [][]int
func (val MySlice) Len() int {
	return len(val)
}
func (val MySlice) Less(i, j int) bool {
	return val[i][0] < val[j][0]
}
func (val MySlice) Swap(i, j int) {
	val[i], val[j] = val[j], val[i]
}

func merge(intervals [][]int) [][]int {
    // fmt.Println(intervals)
    sort.Sort(MySlice(intervals))
    // fmt.Println(intervals)

    result := make([][]int, 0, len(intervals))
    for _, val := range intervals {
        if len(result) == 0 {
            result = append(result, val)
            continue
        }
        if result[len(result) - 1][1] < val[0] {
            result = append(result, val)
        } else {
            if result[len(result) - 1][1] < val[1] {
                result[len(result) - 1][1] = val[1]
            }
        }
    }
    
    return result
}