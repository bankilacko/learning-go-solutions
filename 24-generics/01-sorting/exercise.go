package sorting

import "sort"

// DO NOT REMOVE THIS COMMENT
//go:generate go run ../../exercises-cli.go -student-id=$STUDENT_ID generate

// sortSlice returns a sorted copy of the input slice.
func sortSlice[T ~uint8 | ~int32](input []T) []T {
    result := make([]T, len(input))
    copy(result, input)

    sort.Slice(result, func(i, j int) bool {
        return result[i] < result[j]
    })

    return result
}
