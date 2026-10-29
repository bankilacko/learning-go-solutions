package subtask

import (
    "context"
    "time"
)

// DO NOT REMOVE THIS COMMENT
//go:generate go run ../../exercises-cli.go -student-id=$STUDENT_ID generate

// StartTask starts a subtask with a one-second timeout.
func StartTask(ctx context.Context) (result string, err error) {
    taskCtx, cancel := context.WithTimeout(ctx, time.Second)
    defer cancel()

    resultCh := make(chan string, 1)
    errCh := make(chan error, 1)

    go func() {
        defer close(resultCh)
        defer close(errCh)

        result, err := SubTask(taskCtx)
        errCh <- err
        resultCh <- result
    }()

    select {
    case <-ctx.Done():
        return "", ctx.Err()

    case result := <-resultCh:
        // Prefer the parent context's error if it was cancelled.
        if ctx.Err() != nil {
            return "", ctx.Err()
        }

        subErr := <-errCh
        if subErr != nil {
            return "", subErr
        }

        return "Main task status: " + result, nil
    }
}

// SubTask simulates a long-running operation.
func SubTask(ctx context.Context) (result string, err error) {
    timer := time.NewTimer(200 * time.Millisecond)
    defer timer.Stop()

    select {
    case <-ctx.Done():
        return "", ctx.Err()

    case <-timer.C:
        return "Subtask completed successfully", nil
    }
}
