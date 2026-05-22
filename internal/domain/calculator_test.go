package domain

import (
    "testing"
)

type mockObserver struct {
    lastEvent string
    lastData  interface{}
}

func (m *mockObserver) Update(event string, data interface{}) {
    m.lastEvent = event
    m.lastData = data
}

type mockStrategy struct {
    name   string
    result float64
    err    error
}

func (m mockStrategy) Execute(a, b float64) (float64, error) { return m.result, m.err }
func (m mockStrategy) Name() string                          { return m.name }

func TestCalculator_Compute_Success(t *testing.T) {
    calc := NewCalculator()
    mockObs := &mockObserver{}
    calc.Subscribe(mockObs)

    strat := mockStrategy{name: "test", result: 42, err: nil}
    res, err := calc.Compute(10, 5, strat)

    if err != nil {
        t.Fatalf("unexpected error: %v", err)
    }
    if res != 42 {
        t.Errorf("expected 42, got %v", res)
    }
    if mockObs.lastEvent != "success" {
        t.Errorf("expected 'success', got %s", mockObs.lastEvent)
    }
}

func TestCalculator_Compute_Error(t *testing.T) {
    calc := NewCalculator()
    mockObs := &mockObserver{}
    calc.Subscribe(mockObs)

    errDummy := &mockError{msg: "dummy"}
    strat := mockStrategy{name: "bad", result: 0, err: errDummy}
    _, err := calc.Compute(1, 1, strat)

    if err != errDummy {
        t.Errorf("expected dummy error, got %v", err)
    }
    if mockObs.lastEvent != "error" {
        t.Errorf("expected 'error', got %s", mockObs.lastEvent)
    }
}

type mockError struct{ msg string }

func (e *mockError) Error() string { return e.msg }