// Package main demonstrates collecting errors with errors.Join.
package main

import (
	"errors"
	"fmt"
)

// Exercise 9.3: return one combined error with all validation problems.

// Step 1: Write ValidateForm(username, email, age string) error.
// It should check every field and collect ALL errors into a slice,
// then return them combined with errors.Join.
func ValidateForm(username, email, age string) error {
	// TODO 2: declare a slice to hold errors: var errs []error
	var errs []error
	// TODO 3: if username == "", append an error to errs
	if username == ""{
		errs = append(errs, errors.New("username empty"))
	}
	// TODO 4: if email == "", append an error to errs
	if email == ""{
		errs = append(errs, errors.New("email empty"))
	}
	// TODO 5: if age == "", append an error to errs
	if age == ""{
		errs = append(errs, errors.New("age empty"))
	}
	// TODO 6: if len(errs) == 0, return nil
	if len(errs) == 0 {
		return nil
	}
	// TODO 7: return errors.Join(errs...)
	return errors.Join(errs...)
}

func main() {
	// TODO 8: call ValidateForm with all-empty fields, capture err
	err := ValidateForm("", "", "")

	// TODO 9: if err != nil, print the combined error
		if err != nil{
			fmt.Println(err)
		}
	// TODO 10: call ValidateForm with all-valid fields, capture err
		err = ValidateForm("Bob", "B@Gmail.com", "14")
	// TODO 11: if err != nil, print it
	if err != nil{
		fmt.Println(err)
	}
}
