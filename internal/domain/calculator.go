package domain

type Calculator struct {
    observers []Observer
}

func NewCalculator() *Calculator {
    return &Calculator{observers: []Observer{}}
}

func (c *Calculator) Subscribe(obs Observer) {
    c.observers = append(c.observers, obs)
}

func (c *Calculator) Notify(event string, data interface{}) {
    for _, obs := range c.observers {
        obs.Update(event, data)
    }
}

func (c *Calculator) Compute(a, b float64, op OperationStrategy) (float64, error) {
    result, err := op.Execute(a, b)
    if err != nil {
        c.Notify("error", map[string]interface{}{
            "operation": op.Name(),
            "a": a, "b": b,
            "error": err.Error(),
        })
        return 0, err
    }
    c.Notify("success", map[string]interface{}{
        "operation": op.Name(),
        "a": a, "b": b,
        "result": result,
    })
    return result, nil
}