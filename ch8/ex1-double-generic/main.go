// Package main demonstrates a generic Double function.
package main

import "fmt"

// ============================================================================
// Exercise 8.1 — Generic Double
// ============================================================================
// Goal: Write ONE function that doubles any number type (int, float64, etc.)
// without rewriting it for each type.
// ============================================================================

// Number is a "constraint" — it lists which types are allowed as T.
// The ~ means "this type OR any type whose underlying type is this".
// So MyInt (which is based on int) also matches ~int.
type Number interface {
	~int | ~int8 | ~int16 | ~int32 | ~int64 |
		~uint | ~uint8 | ~uint16 | ~uint32 | ~uint64 | ~uintptr |
		~float32 | ~float64
}

// Double works for ANY type T that satisfies the Number constraint.
// T is a type parameter — Go fills it in automatically when you call Double.
//   Double(1)       -> T becomes int
//   Double(3.5)     -> T becomes float64
//   Double(int64(5)) -> T becomes int64
//
// The body just does n + n. Go knows + works because every type in Number
// supports addition.
func Double[T Number](n T) T {
	return n + n
}

func main() {
	// int -> T is int, prints 2
	fmt.Println(Double(1))

	// float64 -> T is float64, prints 7
	fmt.Println(Double(3.5))

	// int64 -> T is int64, prints 20
	fmt.Println(Double(int64(10)))

	// float32 -> T is float32, prints 5
	fmt.Println(Double(float32(2.5)))

	// You CANNOT call Double("hi") — string is not in Number.
	// That's a compile-time error, which is the point.
}
