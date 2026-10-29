package scanning

import (
    "io"
    "unicode"
)

// DO NOT REMOVE THIS COMMENT
//go:generate go run ../../exercises-cli.go -student-id=$STUDENT_ID generate

// counter reads a text and returns the counted values.
func counter(reader io.Reader) int {
    data, _ := io.ReadAll(reader)

    count := 0
    for _, char := range string(data) {
        if unicode.IsLower(char) {
            count++
        }
    }

    return count
}
