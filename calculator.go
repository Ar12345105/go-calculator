package main

import (
    "fmt"
    "net/http"
    "strconv"
)

func calculatorHandler(w http.ResponseWriter, r *http.Request) {
    op := r.URL.Query().Get("op")
    aStr := r.URL.Query().Get("a")
    bStr := r.URL.Query().Get("b")

    a, err1 := strconv.Atoi(aStr)
    b, err2 := strconv.Atoi(bStr)
    if err1 != nil || err2 != nil {
        fmt.Fprintf(w, "Invalid numbers")
        return
    }

    var result int
    switch op {
    case "add":
        result = a + b
    case "sub":
        result = a - b
    case "mul":
        result = a * b
    case "div":
        if b == 0 {
            fmt.Fprintf(w, "Cannot divide by zero")
            return
        }
        result = a / b
    default:
        fmt.Fprintf(w, "Unknown operation. Use add, sub, mul, or div")
        return
    }

    fmt.Fprintf(w, "Result: %d", result)
}

func main() {
    http.HandleFunc("/calculate", calculatorHandler)
    fmt.Println("Calculator service running on port 8080...")
    http.ListenAndServe(":8080", nil)
}
