package channelmultiplexer

import (
    "context"
    "sync"
)

// DO NOT REMOVE THIS COMMENT
//go:generate go run ../../exercises-cli.go -student-id=$STUDENT_ID generate

// ChannelMultiplex forwards values from all input channels to one output channel.
func ChannelMultiplex(ctx context.Context, inputs []chan any) chan any {
    output := make(chan any)

    var wg sync.WaitGroup
    wg.Add(len(inputs))

    for _, input := range inputs {
        go func(input <-chan any) {
            defer wg.Done()

            for {
                select {
                case <-ctx.Done():
                    return
                case value, ok := <-input:
                    if !ok {
                        return
                    }

                    select {
                    case output <- value:
                    case <-ctx.Done():
                        return
                    }
                }
            }
        }(input)
    }

    go func() {
        wg.Wait()
        close(output)
    }()

    return output
}

// channelMultiplex is kept for the existing package tests.
func channelMultiplex(ctx context.Context, inputs []chan any) chan any {
    return ChannelMultiplex(ctx, inputs)
}
