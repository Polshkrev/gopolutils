package collections

import (
	"fmt"
	"strings"

	"github.com/Polshkrev/gopolutils"
)

var _ Mapping[any, any] = (*Map[any, any])(nil)
var _ Iterable[Pair[any, any]] = (*Map[any, any])(nil)

// A collection of key-value pairs.
type Map[Key comparable, Value any] struct {
	items map[Key]*Value
	size  gopolutils.Size
}

// Consruct a new map.
// Returns a pointer to a new empty map.
func NewMap[Key comparable, Value any]() *Map[Key, Value] {
	var mapping *Map[Key, Value] = new(Map[Key, Value])
	mapping.items = make(map[Key]*Value, 0)
	mapping.size = 0
	return mapping
}

// Insert a key-value pair into the map.
// If the key is already in the map, instead of just quietly not inserting into the map, a [gopolutils.KeyEror] is retruned.
// If a [gopolutils.KeyError] is returned, the mapping is not modified.
func (mapping *Map[Key, Value]) Insert(key Key, value Value) *gopolutils.Exception {
	if mapping.HasKey(key) {
		return gopolutils.NewNamedException(gopolutils.KeyError, "Key '%v' already exists.", key)
	}
	mapping.items[key] = &value
	mapping.size++
	return nil
}

// Access an element at a given key within the map.
// Returns a pointer to the data stored at the given key.
// If the map is empty, a [gopolutils.ValueError] is returned with a nil data pointer.
// If the key is not in the map, a [gopolutils.KeyError] is returned with a nil data pointer.
func (mapping *Map[Key, Value]) At(key Key) (*Value, *gopolutils.Exception) {
	if mapping.IsEmpty() {
		return nil, gopolutils.NewNamedException(gopolutils.ValueError, "Can not access an empty map at key '%+v'.", key)
	} else if !mapping.HasKey(key) {
		return nil, gopolutils.NewNamedException(gopolutils.KeyError, "Key '%+v' does not exist.", key)
	}
	// var value Value = mapping.items[key]
	return mapping.items[key], nil
}

// Update a value within the mapping.
// If the map is empty, a [gopolutils.ValueError] is returned with a nil data pointer.
// If the key does not exist in the mapping, a [gopolutils.KeyError] is returned.
// If a [gopolutils.ValueError] or a [gopolutils.KeyError] is returned, the mapping is not modified.
func (mapping *Map[Key, Value]) Update(key Key, value Value) *gopolutils.Exception {
	if mapping.IsEmpty() {
		return gopolutils.NewNamedException(gopolutils.ValueError, "Can not access an empty map at key '%+v'.", key)
	} else if !mapping.HasKey(key) {
		return gopolutils.NewNamedException(gopolutils.KeyError, "Key '%+v' does not exist.", key)
	}
	mapping.items[key] = &value
	return nil
}

// Access a slice of unique keys within the map.
// Returns a slice of unique keys within the map.
func (mapping Map[Key, _]) Keys() []Key {
	var keys []Key = make([]Key, 0)
	var key Key
	for key = range mapping.items {
		keys = append(keys, key)
	}
	return keys
}

// Access a slice of unique values within the map.
// Returns a slice of unique values within the map.
func (mapping Map[_, Value]) Values() []Value {
	var values []Value = make([]Value, 0)
	var value *Value
	for _, value = range mapping.items {
		values = append(values, *value)
	}
	return values
}

// Remove an item stored at a given key within the map.
// If the map is empty, a [gopolutils.ValueError] is returned.
// If the given key is not stored in the map, a [gopolutils.KeyError] is returned.
// If a [gopolutils.ValueError] or a [gopolutils.KeyError] is returned, the mapping is not modified.
func (mapping *Map[Key, _]) Remove(key Key) *gopolutils.Exception {
	if mapping.IsEmpty() {
		return gopolutils.NewNamedException(gopolutils.ValueError, "Can not remove from an empty map at key '%+v'", key)
	} else if !mapping.HasKey(key) {
		return gopolutils.NewNamedException(gopolutils.KeyError, "Key '%+v' does not exist.", key)
	}
	delete(mapping.items, key)
	mapping.size--
	return nil
}

// Collect a map into a view.
// Returns a slice containing each of the key-value pairs within the map.
func (mapping Map[Key, Value]) Collect() []Pair[Key, Value] {
	var result []Pair[Key, Value] = make([]Pair[Key, Value], 0, mapping.size)
	var key Key
	var value *Value
	for key, value = range mapping.items {
		result = append(result, *NewPair(key, *value))
	}
	return result
}

// Obtain an mapping over the data of the collection.
// Returns an mapping the data of the collection.
func (mapping Map[Key, Value]) Iterator() *Iterator[Pair[Key, Value]] {
	return IteratorFrom(mapping)
}

// Determine if a given key is stored in the map.
// Returns true if the key is stored in the map.
func (mapping Map[Key, _]) HasKey(key Key) bool {
	var found bool
	_, found = mapping.items[key]
	return found
}

// Acces the size of the map.
// Returns the size of the map as an unsigned 64-bit integer.
func (mapping Map[_, _]) Size() gopolutils.Size {
	return mapping.size
}

// Determine if the map is empty.
// Returns true if the length of the underlying data and the size of the map is equal to 0.
func (mapping Map[_, _]) IsEmpty() bool {
	return len(mapping.items) == 0 && mapping.size == 0
}

// Represent the [Map] as a string.
// Returns a string representation of the [Map].
func (mapping Map[Key, Value]) String() string {
	var result strings.Builder
	var items []Pair[Key, Value] = mapping.Collect()
	result.WriteRune('{')
	var index int
	for index = range items {
		if index > 0 {
			result.WriteRune(',')
			result.WriteRune(' ')
		}
		var pair Pair[Key, Value] = items[index]
		fmt.Fprintf(&result, "%+#v: %+#v", pair.first, pair.second)
	}
	result.WriteRune('}')
	return result.String()
}
