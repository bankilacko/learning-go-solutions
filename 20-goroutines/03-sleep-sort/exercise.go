package sleepSort

import "time"

// DO NOT REMOVE THIS COMMENT
//go:generate go run ../../exercises-cli.go -student-id=$STUDENT_ID generate

// reverseSleepSort returns the input uint-slice sorted in reverse order.
func reverseSleepSort(input []uint) []uint {
    results := make(chan uint, len(input))

    for _, n := range input {
        go func(n uint) {
            delay := time.Duration(500-int(n)*10) * time.Millisecond
            time.Sleep(delay)
            results <- n
        }(n)
    }

    sorted := make([]uint, 0, len(input))
    for range input {
        sorted = append(sorted, <-results)
    }

    return sorted
}
