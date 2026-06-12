package main

import "fmt"

func divide(a,b float64) (float64, error) {
	if b == 0 {
		return 0, fmt.Errorf("Cannot divide by zero")
	}
	return a / b, nil // nil indicates no error
}

func main() {
	result, err := divide(10.2, 2)
	if err != nil {
		fmt.Println("Error:" , err) // gracefully handles the error
		return
	}
	fmt.Println("Result:" , result) // prints the result if no error
}