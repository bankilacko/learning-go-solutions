package fibonacci

// DO NOT REMOVE THIS COMMENT
//go:generate go run ../../exercises-cli.go -student-id=$STUDENT_ID generate

// fibonacci returns the n-th Fibonacci number.
func fibonacci(n int) int {
    if n == 0 || n == 1 {
        return n
    }

    return fibonacci(n-1) + fibonacci(n-2)
}
