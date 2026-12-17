// Package main demonstrates custom error types with errors.As.
package main

import (
	"errors"
	"fmt"
	"strings"
)

// Exercise 9.2: custom error type for empty Employee fields.

// 1. Employee struct with exported fields for named initialization.
type Employee struct {
	ID        int
	FirstName string
	LastName  string
	Email     string
}

// 2. EmptyFieldError holds field names that failed validation.
type EmptyFieldError struct {
	Fields []string
}

// 3. Error() satisfies the error interface so EmptyFieldError can be returned as error.
func (e EmptyFieldError) Error() string {
	return "fields " + strings.Join(e.Fields, ", ") + " cannot be empty."
}

// 4. ValidateEmployee checks each field, collects empty/invalid ones, returns EmptyFieldError or nil.
func ValidateEmployee(e Employee) error {
	var fields []string
	if e.ID <= 0 {
		fields = append(fields, "id")
	}
	if e.FirstName == "" {
		fields = append(fields, "FirstName")
	}
	if e.LastName == "" {
		fields = append(fields, "LastName")
	}
	if e.Email == "" {
		fields = append(fields, "Email")
	}
	if len(fields) > 0 {
		return &EmptyFieldError{Fields: fields}
	}
	return nil
}

// 5. printEmptyFields extracts EmptyFieldError via errors.As and prints field names.
func printEmptyFields(err error) {
	if err != nil {
		var emptyErr *EmptyFieldError
		// errors.As finds this type even if wrapped.
		if errors.As(err, &emptyErr) {
			fmt.Println("empty fields:", emptyErr.Fields)
		}
	}
}

func main() {
	user1 := Employee{
		ID:        1,
		FirstName: "John",
		LastName:  "",
		Email:     "J@Gmail.com",
	}

	user2 := Employee{
		ID:        2,
		FirstName: "",
		LastName:  "",
		Email:     "B@Gmail.com",
	}

	// 6. user1 has empty LastName -> error with field "LastName".
	err := ValidateEmployee(user1)
	printEmptyFields(err)

	// 7. user2 has empty FirstName and LastName -> error with both fields.
	err = ValidateEmployee(user2)
	printEmptyFields(err)
}
