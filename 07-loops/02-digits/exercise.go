package digits

// DO NOT REMOVE THIS COMMENT
//go:generate go run ../../exercises-cli.go -student-id=$STUDENT_ID generate

// multiplyDigits returns the product of the digits of n.
func multiplyDigits(n int) int {
    if n == 0 {
        return 0
    }

    product := 1
    for n > 0 {
        digit := n % 10
        product *= digit
        n /= 10
    }
    return product
}
