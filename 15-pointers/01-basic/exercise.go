package pointerbasic

// DO NOT REMOVE THIS COMMENT
//go:generate go run ../../exercises-cli.go -student-id=$STUDENT_ID generate

// retrieveValue returns the value pointed to by pointer.
func retrieveValue(pointer *string) string {
    return *pointer
}
