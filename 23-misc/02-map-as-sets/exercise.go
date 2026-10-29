package search

import (
    "io"
    "regexp"
    "strings"
)

// DO NOT REMOVE THIS COMMENT
//go:generate go run ../../exercises-cli.go -student-id=$STUDENT_ID generate

// search reads a text and a word and returns true if the word appears
// more than once, without case sensitivity.
func contain(reader io.Reader, word string) bool {
    data, err := io.ReadAll(reader)
    if err != nil {
        return false
    }

    re := regexp.MustCompile(`[^a-zA-Z0-9 ]+`)
    text := strings.ToLower(re.ReplaceAllString(string(data), " "))
    target := strings.ToLower(re.ReplaceAllString(word, ""))
    if target == "" {
        return false
    }

    counts := make(map[string]int)

    for _, token := range strings.Fields(text) {
        counts[token]++
    }

    return counts[target] > 1
}
