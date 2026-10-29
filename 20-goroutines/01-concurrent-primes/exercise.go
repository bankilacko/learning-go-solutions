package concurrentprimes

import (
    "runtime"
    "sort"
    "sync"
)

// DO NOT REMOVE THIS COMMENT
//go:generate go run ../../exercises-cli.go -student-id=$STUDENT_ID generate

// GeneratePrimes returns all prime numbers less than or equal to n,
// sorted in ascending order.
func GeneratePrimes(n int) []int {
    if n < 2 {
        return []int{}
    }

    jobs := make(chan int)
    primes := make(chan int)

    workers := runtime.NumCPU()
    var wg sync.WaitGroup

    wg.Add(workers)

    for i := 0; i < workers; i++ {
        go func() {
            defer wg.Done()

            for candidate := range jobs {
                if isPrime(candidate) {
                    primes <- candidate
                }
            }
        }()
    }

    go func() {
        defer close(jobs)

        for candidate := 2; candidate <= n; candidate++ {
            jobs <- candidate
        }
    }()

    go func() {
        wg.Wait()
        close(primes)
    }()

    result := []int{}
    for prime := range primes {
        result = append(result, prime)
    }

    sort.Ints(result)
    return result
}

// isPrime reports whether n is a prime number.
func isPrime(n int) bool {
    if n < 2 {
        return false
    }

    for divisor := 2; divisor <= n/divisor; divisor++ {
        if n%divisor == 0 {
            return false
        }
    }

    return true
}
