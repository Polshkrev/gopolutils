package collections

import (
	"fmt"
	"strings"

	"github.com/Polshkrev/gopolutils"
)

var _ Collection[any] = (*Stack[any])(nil)
var _ Iterable[any] = (*Stack[any])(nil)

// Implementation of a stack.
type Stack[Type any] struct {
	items []Type
	size  gopolutils.Size
}

// Construct a new stack.
// Returns a pointer to a new stack.
func NewStack[Type any]() *Stack[Type] {
	var stack *Stack[Type] = new(Stack[Type])
	stack.items = make([]Type, 0)
	stack.size = 0
	return stack
}

// Append an item to the stack.
func (stack *Stack[Type]) Append(item Type) {
	stack.items = append(stack.items, item)
	stack.size++
}

// Append multiple items to the stack.
func (stack *Stack[Type]) Extend(items View[Type]) {
	var i int
	for i = range items.Collect() {
		var item Type = items.Collect()[i]
		stack.Append(item)
	}
}

// Access the data stored on the stack at a given index.
// Returns a pointer to the data stored on the stack at the given index.
// If the stack is evaluated to be empty, a [gopolutils.ValueError] is returned with a nil data pointer.
// If the index is greater than the size of the stack, an [gopolutils.OutOfRangeError] is returned with a nil data pointer.
func (stack *Stack[Type]) At(index gopolutils.Size) (*Type, *gopolutils.Exception) {
	if stack.IsEmpty() {
		return nil, gopolutils.NewNamedException(gopolutils.ValueError, "Can not access an empty stack at index %d.", index)
	} else if index >= stack.size {
		return nil, gopolutils.NewNamedException(gopolutils.OutOfRangeError, "Can not access stack of size %d at index %d.", stack.size, index)
	}
	return &stack.items[index], nil
}

// Update a value within the stack.
// If the stack is empty, a [gopolutils.ValueError] is returned.
// If the given index is greater than the stack size, an [gopolutils.OutOfRangeError] is returned.
// If a [gopolutils.ValueError] or an [gopolutils.OutOfRangeError] is returned, the stack is not modified.
func (stack *Stack[Type]) Update(index gopolutils.Size, value Type) *gopolutils.Exception {
	if stack.IsEmpty() {
		return gopolutils.NewNamedException(gopolutils.ValueError, "Can not access an empty stack at index %d.", index)
	} else if index >= stack.size {
		return gopolutils.NewNamedException(gopolutils.OutOfRangeError, "Can not access stack of size %d at index %d.", stack.size, index)
	}
	stack.items[index] = value
	return nil
}

// Remove the data stored on the stack at a given index.
// If the stack is empty, a [gopolutils.ValuError] is returned.
// If the given index is greater than the size of the stack, an [gopolutils.OutOfRangeError] is returned.
// If a [gopolutils.ValueError] or an [gopolutils.OutOfRangeError] is returned, the stack is not modified.
func (stack *Stack[_]) Remove(index gopolutils.Size) *gopolutils.Exception {
	if stack.IsEmpty() {
		return gopolutils.NewNamedException(gopolutils.ValueError, "Can not remove from an empty stack at index %d.", index)
	} else if index >= stack.size {
		return gopolutils.NewNamedException(gopolutils.OutOfRangeError, "Can not remove element of stack of size %d at index %d.", stack.size, index)
	}
	stack.items = append(stack.items[:index], stack.items[index+1:]...)
	stack.size--
	return nil
}

// Pop the last appended item from the stack.
//
// This is the implementation of a "First In Last Out" data structure.
// As the name suggests, when the last item is popped off the stack, it is also removed from the stack.
// Returns a pointer to the last item in the stack.
// If the stack is evaluated to be empty, a [gopolutils.ValueError] is returned with a nil data pointer.
// If a [gopolutils.ValueError] is returned, the stack is not modified.
func (stack *Stack[Type]) Pop() (*Type, *gopolutils.Exception) {
	if stack.IsEmpty() {
		return nil, gopolutils.NewNamedException(gopolutils.ValueError, "Can not pop from an empty stack.")
	}
	var index int = len(stack.items) - 1
	var last Type
	last, stack.items = stack.items[index], stack.items[:index]
	stack.size--
	return &last, nil
}

// Peek at the last appended item from the stack.
//
// This is the implementation of a "First In Last Out" data structure.
// Unlike pop, this method accesses the data on the stack without modifying the stack itself.
// Returns a pointer to the last item in the stack.
// If the stack is evaluated to be empty, a [gopolutils.ValueError] is returned with a nil data pointer.
func (stack *Stack[Type]) Peek() (*Type, *gopolutils.Exception) {
	if stack.IsEmpty() {
		return nil, gopolutils.NewNamedException(gopolutils.ValueError, "Can not peek from an empty stack.")
	}
	return &stack.items[len(stack.items)-1], nil
}

// Obtain an stack over the data of the collection.
// Returns an stack the data of the collection.
func (stack Stack[Type]) Iterator() *Iterator[Type] {
	return IteratorFrom(stack)
}

// Determine if the stack is empty.
// Returns true if the length of the underlying data and the size of the stack is equal to 0.
func (stack Stack[_]) IsEmpty() bool {
	return len(stack.items) == 0 && stack.size == 0
}

// Collect the data stored in the stack as a slice.
// Returns a view into the data stored in the stack.
func (stack Stack[Type]) Collect() []Type {
	return stack.items
}

// Get a pointer to a slice of the data within stack.
// Returns a mutable pointer to the underlying data within the stack.
func (stack *Stack[Type]) Items() *[]Type {
	return &stack.items
}

// Access the size of the stack.
// Returns the size of the stack as an unsigned 64-bit integer.
func (stack Stack[_]) Size() gopolutils.Size {
	return stack.size
}

// Represent the [Stack] as a string.
// Returns a string representation of the [Stack].
func (stack Stack[Type]) String() string {
	var result strings.Builder
	var items []Type = stack.Collect()
	result.WriteRune('[')
	var index int
	for index = len(items) - 1; index >= 0; index-- {
		fmt.Fprintf(&result, "%+v", items[index])
		if index > 0 {
			result.WriteRune(',')
			result.WriteRune(' ')
		}
	}
	result.WriteRune(']')
	return result.String()
}
