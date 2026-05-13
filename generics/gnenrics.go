package main

import (
	"fmt"

	"golang.org/x/exp/constraints"
)

func Print[T any](x T) {
	fmt.Println(x)
}

// Generic Function with Type Constraint
func PrintNumber[T int | float64](x T) {
	fmt.Println("number =======", x)
}

func contains[T comparable](s []T, v T) bool {
	for _, i := range s {
		if i == v {
			return true
		}
	}
	return false
}

// Define Custom Constraints
type Number interface {
	int | float64 | int64 | float32 | int32
}

func min[T Number](a, b T) T {
	if a < b {
		return a
	}
	return b

}

// Built-in Constraints
func sort[T constraints.Ordered](slice []T) []T {
	// Simple bubble sort
	for i := 0; i < len(slice); i++ {
		for j := i + 1; j < len(slice); j++ {
			if slice[i] > slice[j] {
				slice[i], slice[j] = slice[j], slice[i]
			}
		}
	}
	return slice
}

// Generic Struct
type Stack[T any] struct {
	items []T
}

// Generics Maps
type Cache[K comparable, V any] struct {
	data map[K]V
}

func NewCache[K comparable, V any]() *Cache[K, V] {
	return &Cache[K, V]{
		data: make(map[K]V),
	}
}

func (c *Cache[K, V]) Set(key K, value V) {
	c.data[key] = value
}

func (c *Cache[K, V]) Get(key K) (V, bool) {
	value, ok := c.data[key]
	return value, ok
}

type Set = map[string]struct{}

func main() {
	fmt.Println("Generics in Go")
	// Print(23)
	// Print("gog")
	// Print(true)

	// PrintNumber(45.7)

	// s := []int{1, 2, 3, 4, 5}
	// fmt.Println(contains(s, 33))

	// fmt.Println(min(3, 5))

	// nums := []int{5, 2, 8, 1, 9}
	// fmt.Println(sort(nums))

	c1 := NewCache[int, int]()
	c1.Set(1, 200)
	c1.Set(2, 34)
	if value, ok := c1.Get(3); ok {
		fmt.Println("Value for key 1:", value)
	} else {
		fmt.Println("Key not found")
	}

}
