package collections

import (
	"fmt"
	"strings"
)

// Representation of a pair — or de facto tuple — structure.
type Pair[First any, Second any] struct {
	first  First
	second Second
}

// Construct a new pair given two arguments of each respective type variables.
// This constructor resturns a pointer to a newly constructed pair.
func NewPair[First any, Second any](first First, second Second) *Pair[First, Second] {
	var pair *Pair[First, Second] = new(Pair[First, Second])
	pair.first = first
	pair.second = second
	return pair
}

// Return a pointer to the first property of the pair.
func (pair Pair[First, _]) First() First {
	return pair.first
}

// Return a pointer to the second property of the pair.
func (pair Pair[_, Second]) Second() Second {
	return pair.second
}

// Set the first property of the pair.
func (pair *Pair[First, _]) SetFirst(first First) {
	pair.first = first
}

// Set the second property of the pair.
func (pair *Pair[_, Second]) SetSecond(second Second) {
	pair.second = second
}

// Set each of the properties of the pair.
func (pair *Pair[First, Second]) Set(first First, second Second) {
	pair.first = first
	pair.second = second
}

// Swap two pairs with the same types.
// Both the original pair and the operand passed into the function will be modified.
func (pair *Pair[First, Second]) Swap(operand *Pair[First, Second]) {
	*pair, *operand = *operand, *pair
}

// Flip the values of a pair.
// Returns a new pair where the first value of the original pair is second and the second value of the original pair is first.
func (pair *Pair[First, Second]) Flip() *Pair[Second, First] {
	return NewPair(pair.second, pair.first)
}

// Get a tuple of each of the properties in the pair.
// Returns a pointer to each of the properties in the pair.
func (pair *Pair[First, Second]) Items() (*First, *Second) {
	return &pair.first, &pair.second
}

// Represent the [Pair] as a string.
// Returns a string representation of the [Pair].
func (pair Pair[First, Second]) String() string {
	var result strings.Builder
	result.WriteRune('(')
	fmt.Fprintf(&result, "%+v, %+v", pair.first, pair.second)
	result.WriteRune(')')
	return result.String()
}
