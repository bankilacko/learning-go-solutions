package factorial

// DO NOT REMOVE THIS COMMENT
//go:generate go run ../../exercises-cli.go -student-id=$STUDENT_ID generate

// calcAbs returns the absolute value of n.
func calcAbs(n int) int {
    if n < 0 {
        return -n
    }
    return n
}
