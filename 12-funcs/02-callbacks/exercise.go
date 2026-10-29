package calculator

// DO NOT REMOVE THIS COMMENT
//go:generate go run ../../exercises-cli.go -student-id=$STUDENT_ID generate

// OperationType identifies a calculator operation.
type OperationType int

const (
    Add OperationType = iota
    Subtract
    Multiply
)

// String returns the name of the operation.
func (op OperationType) String() string {
    switch op {
    case Add:
        return "Add"
    case Subtract:
        return "Subtract"
    case Multiply:
        return "Multiply"
    default:
        return "Unknown"
    }
}

// operationFunc represents a callback for an arithmetic operation.
type operationFunc func(a, b float64) float64

// operations maps operation types to their callback functions.
var operations = map[OperationType]operationFunc{
    Add: func(a, b float64) float64 {
        return a + b
    },
    Subtract: func(a, b float64) float64 {
        return a - b
    },
    Multiply: func(a, b float64) float64 {
        return a * b
    },
}

// Calculate applies the selected operation to a and b.
func Calculate(op OperationType, a, b float64) float64 {
    operation, ok := operations[op]
    if !ok {
        return 0
    }

    return operation(a, b)
}
