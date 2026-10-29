package narithmetic

// DO NOT REMOVE THIS COMMENT
//go:generate go run ../../exercises-cli.go -student-id=$STUDENT_ID generate

// nArithmetic returns the result of an arithmetic operation over "n" elements.
func nArithmetic(elems [10]int) int {
    product := 1

    for _, elem := range elems {
        product *= elem
    }

    return product
}
