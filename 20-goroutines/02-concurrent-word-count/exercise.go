package wordcount

import (
    "strings"
    "sync"
)

// DO NOT REMOVE THIS COMMENT
//go:generate go run ../../exercises-cli.go -student-id=$STUDENT_ID generate

// CountWords counts the occurrences of words in the input texts concurrently.
func CountWords(texts []string) map[string]int {
    counts := make(map[string]int)
    words := make(chan string)

    var wg sync.WaitGroup
    wg.Add(len(texts))

    for _, text := range texts {
        go func(text string) {
            defer wg.Done()

            for _, word := range strings.Fields(text) {
                words <- word
            }
        }(text)
    }

    go func() {
        wg.Wait()
        close(words)
    }()

    for word := range words {
        counts[word]++
    }

    return counts
}
