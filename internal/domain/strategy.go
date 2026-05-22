package domain

type OperationStrategy interface {
    Execute(a, b float64) (float64, error)
    Name() string
}