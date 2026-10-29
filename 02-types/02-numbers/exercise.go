package calculator

import (
	"math"
	"strconv"
)

// DO NOT REMOVE THIS COMMENT
//go:generate go run ../../exercises-cli.go -student-id=$STUDENT_ID generate

func gmean(x, y float64) int {
	return int(math.Round(math.Sqrt(x * y)))
}

func gmeanString(x, y string) (int, error) {
	fx, err := strconv.ParseFloat(x, 64)
	if err != nil {
		return 0, err
	}

	fy, err := strconv.ParseFloat(y, 64)
	if err != nil {
		return 0, err
	}

	return gmean(fx, fy), nil
}
