package closures

import "errors"

// DO NOT REMOVE THIS COMMENT
//go:generate go run ../../exercises-cli.go -student-id=$STUDENT_ID generate

func proxy(limit int, fn func() int) func() (int, error) {
    calls := 0

    return func() (int, error) {
        if calls >= limit {
            return 0, errors.New("call limit exceeded")
        }

        calls++
        return fn(), nil
    }
}
