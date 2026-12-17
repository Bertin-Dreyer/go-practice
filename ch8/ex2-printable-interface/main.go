// Package main demonstrates a generic Printable interface.
package main

import "fmt"

// ============================================================================
// Exercise 8.2 — Generic Printable Interface
// ============================================================================
// Goal: An interface that matches types which:
//   1) implement fmt.Stringer (have a String() string method)
//   2) have underlying type int or float64
// Then write one function that prints any such type.
// ============================================================================

// Printable matches a type T if:
//   - T has a String() string method (satisfies fmt.Stringer), AND
//   - T's underlying type is int or float64 (~int | ~float64)
//
// The ~ means underlying type, so MyInt (based on int) matches ~int.
type Printable interface {
	~int | ~float64
	fmt.Stringer
}

// MyInt is int with a custom String() method.
// Underlying type is int, so it matches ~int.
// It has String(), so it matches fmt.Stringer.
// Therefore MyInt satisfies Printable.
type MyInt int

func (m MyInt) String() string {
	return fmt.Sprintf("MyInt(%d)", int(m))
}

// MyFloat is float64 with a custom String() method.
// Underlying type is float64, so it matches ~float64.
// It has String(), so it matches fmt.Stringer.
// Therefore MyFloat satisfies Printable.
type MyFloat float64

func (m MyFloat) String() string {
	return fmt.Sprintf("MyFloat(%.2f)", float64(m))
}

// PrintValue takes any value P that satisfies Printable and prints it.
// T is inferred automatically — you write PrintValue(MyInt(5)) and Go knows
// T is MyInt.
//
// Inside, p.String() calls the type's own String() method.
//   MyInt(5)   -> prints "MyInt(5)"
//   MyFloat(3.14) -> prints "MyFloat(3.14)"
func PrintValue[T Printable](p T) {
	fmt.Println(p.String())
}

func main() {
	PrintValue(MyInt(5))      // MyInt(5)
	PrintValue(MyFloat(3.14)) // MyFloat(3.14)

	// You CANNOT do PrintValue(5) — plain int has no String() method,
	// so it doesn't satisfy fmt.Stringer, so it's not Printable.
	// That's a compile-time error — good, it catches mistakes early.
}
