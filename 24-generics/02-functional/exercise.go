package functional

// DO NOT REMOVE THIS COMMENT
//go:generate go run ../../exercises-cli.go -student-id=$STUDENT_ID generate

// reduce accumulates the elements of a slice into a single value.
func reduce[E, R any](values []E, initial R, operation func(R, E) R) R {
    result := initial

    for _, value := range values {
        result = operation(result, value)
    }

    return result
}
