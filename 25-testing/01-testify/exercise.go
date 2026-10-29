package testimony

import (
    "testing"

    "github.com/stretchr/testify/assert"
)

// DO NOT REMOVE THIS COMMENT
//go:generate go run ../../exercises-cli.go -student-id=$STUDENT_ID generate

// StrNCpyINbounds tests copying a limited number of characters.
func StrNCpyINbounds(t *testing.T) {
    dest := "Hello"
    strncpy(&dest, "World", 3)
    assert.Equal(t, "Wor", dest)
}

// StrNCpyEmptyDestination tests copying into an empty destination.
func StrNCpyEmptyDestination(t *testing.T) {
    dest := ""
    strncpy(&dest, "World", 3)
    assert.Equal(t, "Wor", dest)
}

// StrNCpyEmptySource tests copying from an empty source.
func StrNCpyEmptySource(t *testing.T) {
    dest := "Hi"
    strncpy(&dest, "", 1)
    assert.Equal(t, "", dest)
}
