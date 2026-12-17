package collections

import (
	"github.com/Polshkrev/gopolutils"
)

var _ Collection[any] = (*Deque[any])(nil)
var _ Iterable[any] = (*Deque[any])(nil)

const (
	defaultCapacity gopolutils.Size = 64 // Default capacity for the deque.
)

// Representation of a double-ended queue.
type Deque[Type any] struct {
	capacity gopolutils.Size
	*DoublyLinkedList[Type]
}

// Construct a new [Deque].
// Returns a new [Deque] of nodes with a head and tail initially pointing to nil.
func NewDeque[Type any]() *Deque[Type] {
	return NewSizedDeque[Type](defaultCapacity)
}

// Construct a new [Deque] with a given capacity.
// Returns a new [Deque] of nodes with a given capacity and a head and tail initially pointing to nil.
func NewSizedDeque[Type any](capacity gopolutils.Size) *Deque[Type] {
	var deque *Deque[Type] = new(Deque[Type])
	deque.DoublyLinkedList = NewDoublyLinkedList[Type]()
	deque.capacity = capacity
	return deque
}

// Append a given item into the deque.
func (deque *Deque[Type]) Append(item Type) {
	if deque.capacity == 0 {
		return
	} else if deque.IsFull() {
		var except *gopolutils.Exception = deque.Remove(deque.Size() - 1)
		if except != nil {
			panic(except)
		}
	}
	deque.DoublyLinkedList.Append(item)
	var except *gopolutils.Exception = deque.Use(deque.Size() - 1)
	if except != nil {
		panic(except)
	}
}

// Link a given [SingleNode] to the front of the [Deque].
func (list *Deque[Type]) linkFront(node *Node[Type]) {
	node.previous = nil
	node.next = list.head
	if list.head == nil {
		list.tail = node
	} else {
		list.head.previous = node
	}
	list.head = node
}

// Move the element at the given index to the front of the list.
// If the [Deque] is empty, a [gopolutils.ValueError] is returned.
// If the given index is greater than or equal to the size of the list, an [gopolutils.IndexError] is returned.
func (list *Deque[Type]) Use(index gopolutils.Size) *gopolutils.Exception {
	if list.IsEmpty() {
		return gopolutils.NewNamedException(gopolutils.ValueError, "Can not move an element in an empty list at index %d.", index)
	} else if index >= list.size {
		return gopolutils.NewNamedException(gopolutils.IndexError, "Can not move an element in a list of size %d at index %d.", list.size, index)
	} else if index == 0 {
		return nil
	}
	var node *Node[Type] = list.traverse(index)
	list.unlink(node)
	list.linkFront(node)
	return nil
}

// Determine if the list is full.
// Returns true if the size of the list is equal to the given capacity of the list, else false.
func (deque Deque[Type]) IsFull() bool {
	return deque.size >= deque.capacity
}
