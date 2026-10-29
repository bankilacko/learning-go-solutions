package pipeline

// DO NOT REMOVE THIS COMMENT
//go:generate go run ../../exercises-cli.go -student-id=$STUDENT_ID generate

// generator sends the input numbers through a channel.
func generator(nums []int) <-chan int {
    out := make(chan int)

    go func() {
        defer close(out)

        for _, num := range nums {
            out <- num
        }
    }()

    return out
}

// adder increments each input number by 1.
func adder(in <-chan int) <-chan float32 {
    out := make(chan float32)

    go func() {
        defer close(out)

        for num := range in {
            out <- float32(num + 1)
        }
    }()

    return out
}

// collector collects all values until the input channel closes.
func collector(in <-chan float32) []float32 {
    result := make([]float32, 0)

    for num := range in {
        result = append(result, num)
    }

    return result
}
