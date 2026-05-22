package main

import (
    "flag"
    "fmt"
    "os"

    "github.com/Aleksei-Ianin/PR3_Calculator/internal/domain"
    "github.com/Aleksei-Ianin/PR3_Calculator/internal/patterns"
)

func main() {
    var a, b float64
    var op string
    flag.Float64Var(&a, "a", 0, "первое число")
    flag.Float64Var(&b, "b", 0, "второе число")
    flag.StringVar(&op, "op", "", "операция (add, subtract, multiply, divide, power или +, -, *, /, ^)")
    showHelp := flag.Bool("h", false, "вывести справку")
    flag.Usage = func() {
        fmt.Fprintf(os.Stderr, "Использование: %s [опции]\n", os.Args[0])
        fmt.Fprintln(os.Stderr, "Опции:")
        flag.PrintDefaults()
        fmt.Fprintf(os.Stderr, "\nПример: %s -a 5 -b 3 -op add\n", os.Args[0])
    }
    flag.Parse()

    if *showHelp || flag.NFlag() == 0 {
        flag.Usage()
        os.Exit(0)
    }

    calc := domain.NewCalculator()
    calc.Subscribe(patterns.ConsoleLogger{})

    factory := patterns.OperationFactory{}
    strategy, err := factory.Create(op)
    if err != nil {
        fmt.Fprintf(os.Stderr, "Ошибка: неизвестная операция '%s'\n", op)
        os.Exit(1)
    }

    result, err := calc.Compute(a, b, strategy)
    if err != nil {
        fmt.Fprintf(os.Stderr, "Ошибка вычисления: %v\n", err)
        os.Exit(1)
    }

    fmt.Printf("Результат: %v\n", result)
}