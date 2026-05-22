package patterns

import (
    "fmt"
)

type ConsoleLogger struct{}

func (l ConsoleLogger) Update(event string, data interface{}) {
    switch event {
    case "success":
        m := data.(map[string]interface{})
        fmt.Printf("[LOG] %.2f %s %.2f = %.2f\n",
            m["a"], m["operation"], m["b"], m["result"])
    case "error":
        m := data.(map[string]interface{})
        fmt.Printf("[ERROR] %s: %.2f %s %.2f -> %s\n",
            m["operation"], m["a"], m["operation"], m["b"], m["error"])
    }
}