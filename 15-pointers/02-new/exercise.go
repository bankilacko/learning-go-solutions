package pointernew

// DO NOT REMOVE THIS COMMENT
//go:generate go run ../../exercises-cli.go -student-id=$STUDENT_ID generate

// newValue returns a pointer to a float64 with the value 12.05.
func newValue() *float64 {
    value := new(float64)
    *value = 12.05
    return value
}
