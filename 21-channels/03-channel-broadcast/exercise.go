package channelbroadcaster

import "context"

// DO NOT REMOVE THIS COMMENT
//go:generate go run ../../exercises-cli.go -student-id=$STUDENT_ID generate

// channelBroadcast broadcasts input values to all output channels.
func channelBroadcast(ctx context.Context, input <-chan any, outputs []chan<- any) {
    go func() {
        defer func() {
            for _, output := range outputs {
                close(output)
            }
        }()

        for {
            // Stop if the context has been cancelled.
            if ctx.Err() != nil {
                return
            }

            select {
            case <-ctx.Done():
                return

            case value, ok := <-input:
                if !ok {
                    return
                }

                for _, output := range outputs {
                    if ctx.Err() != nil {
                        return
                    }

                    // Do not block if an output channel is full.
                    select {
                    case output <- value:
                    case <-ctx.Done():
                        return
                    default:
                    }
                }
            }
        }
    }()
}
