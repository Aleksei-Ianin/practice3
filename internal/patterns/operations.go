package patterns

import (
    "errors"
    "math"
)

type Add struct{}
func (Add) Execute(a, b float64) (float64, error) { return a + b, nil }
func (Add) Name() string { return "add" }

type Subtract struct{}
func (Subtract) Execute(a, b float64) (float64, error) { return a - b, nil }
func (Subtract) Name() string { return "subtract" }

type Multiply struct{}
func (Multiply) Execute(a, b float64) (float64, error) { return a * b, nil }
func (Multiply) Name() string { return "multiply" }

type Divide struct{}
func (Divide) Execute(a, b float64) (float64, error) {
    if b == 0 {
        return 0, errors.New("division by zero")
    }
    return a / b, nil
}
func (Divide) Name() string { return "divide" }

type Power struct{}
func (Power) Execute(a, b float64) (float64, error) {
    return math.Pow(a, b), nil
}
func (Power) Name() string { return "power" }