package main

import "fmt"

// Step 1: Add returns the sum of a and b.
//
// Step 2: godoc comment above the function documents what it does.
func Add(a, b int) int {
	return a + b
}

func main() {
	// Step 3: Print Add(2, 3) to verify it works.
	fmt.Println("Add(2, 3) =", Add(2, 3))
}
