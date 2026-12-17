// Package main demonstrates sentinel errors with errors.Is.
package main

import (
	"errors"
	"fmt"
)

// Exercise 9.1: sentinel error for invalid IDs.

// 1. sentinel error — package-level identity value for "invalid id".
var ErrInvalidID = errors.New("invalid id")

// 2. LookupUser returns the sentinel when id is bad so callers detect it.
func LookupUser(id int) (string, error) {
	// 3. bad id -> return sentinel instead of a plain error string.
	if id <= 0 {
		return "", ErrInvalidID
	}
	return "Valid ID!", nil
}

func main() {
	// 4. valid id -> err is nil.
	_, err := LookupUser(1)

	// 5. invalid id -> err holds ErrInvalidID.
	_, err = LookupUser(-1)

	// 6. errors.Is matches err against the sentinel (and anything it wraps).
	if errors.Is(err, ErrInvalidID) {
		fmt.Println("that ID is not valid")
	}
}
