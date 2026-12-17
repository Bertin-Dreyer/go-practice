// Package main demonstrates a generic Add function.
package main

import "fmt"

// Exercise 10.3:
// Change Add to make it generic. Import golang.org/x/exp/constraints.
// Combine Integer and Float types into an interface called Number.
// Rewrite Add to take two parameters of type Number and return Number.
// Version your module again (backward-breaking change = v2.0.0).

// Step 1: Import "golang.org/x/exp/constraints".

// Step 2: Define Number interface combining constraints.Integer | constraints.Float.

// Step 3: Write AddGeneric[T Number](a, b T) T.

func main() {
	// Step 4: Test AddGeneric with int.
	// Step 5: Test AddGeneric with float64.
	// Step 6: Test AddGeneric with int64.
	fmt.Println("TODO: implement ex3-generic-add-v2")
}
