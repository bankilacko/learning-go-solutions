package filteringdata

// DO NOT REMOVE THIS COMMENT
//go:generate go run ../../exercises-cli.go -student-id=$STUDENT_ID generate

// filterData filters a slice based in an index slice.
func filterData(keys []string, indices []int) [10]string {
    var result [10]string

    if len(keys) != len(indices) {
        return result
    }

    count := 0
    for i, index := range indices {
        if index%2 != 0 {
            if count >= len(result) {
                break
            }
            result[count] = keys[i]
            count++
        }
    }

    return result
}
