package patterns

import (
    "errors"
    "github.com/Aleksei-Ianin/PR3_Calculator/internal/domain"
)

type OperationFactory struct{}

func (f OperationFactory) Create(opName string) (domain.OperationStrategy, error) {
    switch opName {
    case "add", "+":
        return Add{}, nil
    case "subtract", "-":
        return Subtract{}, nil
    case "multiply", "*":
        return Multiply{}, nil
    case "divide", "/":
        return Divide{}, nil
    case "power", "^":
        return Power{}, nil
    default:
        return nil, errors.New("unknown operation")
    }
}