package main

import (
	"errors"
	"fmt"
)

func divide(a, b float64) (float64, error) {
	if b == 0 {
		return 0, errors.New("division by zero not allowed !")
	}
	return a / b, nil
}

func withdraw(amount, balance float64) (float64, error) {
	if amount > balance {
		return 0, fmt.Errorf("insufficient funds: have %.2f, want %.2f", balance, amount)
	}
	return balance - amount, nil

}

type ValidationError struct {
	field   string
	message string
}

func (e *ValidationError) Error() string {
	return fmt.Sprintf("validation error on field '%s': %s", e.field, e.message)
}

func validateAge(age int) error {
	if age < 0 {
		return &ValidationError{
			field:   "age",
			message: "age cannot be negative",
		}
	}

	if age < 18 {
		return &ValidationError{
			field:   "age",
			message: "age must be at least 18",
		}
	}

	return nil
}

var (
	ErroNotFound      = errors.New("resource not found")
	ErrUnauthorized   = errors.New("unauthorized access")
	ErrInternalServer = errors.New("internal server error")
)

func getUser(id int) error {
	if id == 0 {
		return fmt.Errorf("invalid user id %w", ErroNotFound)
	}
	return nil
}

func main() {
	fmt.Println("Errors in Go")

	// if result, err := divide(19, 10); err != nil {
	// 	fmt.Println("Error:", err)
	// } else {
	// 	fmt.Println("Result:", result)
	// }

	// balance := 100.0

	// if result, err := withdraw(10, balance); err != nil {
	// 	fmt.Println("Error:", err)
	// } else {
	// 	fmt.Println("Result:", result)
	// }

	// age := 12
	// err := validateAge(age)

	// if err != nil {
	// 	fmt.Println("Validation Error:", err)
	// } else {
	// 	fmt.Println("Age is valid")
	// }

	err := getUser(0)

	// if errors.Is(err, ErroNotFound) {
	// 	fmt.Println(err)
	// } else {
	// 	fmt.Println("User found")
	// }

	var validationErr *ValidationError

	if errors.As(err, &validationErr) {
		fmt.Println("Validation Error :------", validationErr.field)
	}

}
