package patterns

import (
    "testing"
)

func TestOperationFactory(t *testing.T) {
    factory := OperationFactory{}
    tests := []struct {
        name    string
        op      string
        wantErr bool
    }{
        {"add", "add", false},
        {"add_sym", "+", false},
        {"subtract", "subtract", false},
        {"subtract_sym", "-", false},
        {"multiply", "multiply", false},
        {"multiply_sym", "*", false},
        {"divide", "divide", false},
        {"divide_sym", "/", false},
        {"power", "power", false},
        {"power_sym", "^", false},
        {"unknown", "bad", true},
    }
    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            _, err := factory.Create(tt.op)
            if (err != nil) != tt.wantErr {
                t.Errorf("Create(%q) error = %v, wantErr %v", tt.op, err, tt.wantErr)
            }
        })
    }
}