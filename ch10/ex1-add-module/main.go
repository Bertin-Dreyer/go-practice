// Package main demonstrates importing and using the addmod package.
package main

import (
	"fmt"

	"github.com/Bertin-Dreyer/go-practice/addmod"
)

// main runs a demonstration of addmod.Add with sample values.
func main() {
	result := addmod.Add(2, 3)

	fmt.Println("Result is", result)
}
