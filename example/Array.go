/*
................................................................................
.                  Copyright (c) 2025.  All Rights Reserved.                   .
................................................................................
.  DO NOT ALTER OR REMOVE COPYRIGHT NOTICES OR THIS FILE HEADER.               .
.                                                                              .
.  This code is free software; you can redistribute it and/or modify it under  .
.  the terms of The MIT License (MIT), as published by the Open Source         .
.  Initiative. (See https://opensource.org/license/MIT)                        .
................................................................................
*/

package example

import (
	fmt "fmt"
	syn "sync"
)

// CLASS INTERFACE

// Access Function

func ArrayClass[V any]() ArrayClassLike[V] {
	return arrayClass[V]()
}

// Constructor Methods

func (c *arrayClass_[V]) Array(
	intrinsic []V,
) ArrayLike[V] {
	var array = array_[V](intrinsic)
	return array
}

func (c *arrayClass_[V]) ArrayWithSize(
	size Ordinal,
) ArrayLike[V] {
	var goArray = make([]V, int(size)) // All values are initialized to "zero".
	var array = array_[V](goArray)
	return array
}

func (c *arrayClass_[V]) ArrayFromSequence(
	sequence Sequential[V],
) ArrayLike[V] {
	var size = sequence.GetSize()
	var goArray = make([]V, int(size))
	var values = sequence.AsArray()
	copy(goArray, values)
	var array = array_[V](goArray)
	return array
}

// Constant Methods

// Function Methods

func (c *arrayClass_[V]) Merge(
	first ArrayLike[V],
	second ArrayLike[V],
) ArrayLike[V] {
	var array = append(
		first.GetIntrinsic(),
		second.GetIntrinsic()...,
	)
	var merged = array_[V](array)
	return merged
}

// INSTANCE INTERFACE

// Principal Methods

func (v array_[V]) GetClass() ArrayClassLike[V] {
	return arrayClass[V]()
}

func (v array_[V]) GetIntrinsic() []V {
	return []V(v)
}

func (v array_[V]) SortValuesWithRanker(
	ranker RankingFunction[V],
) {
	v.sortValues([]V(v), ranker)
}

// Attribute Methods

// Accessible[V] Methods

func (v array_[V]) GetValue(
	index Ordinal,
) V {
	var array = v.GetIntrinsic()
	var value = array[index-1]
	return value
}

func (v array_[V]) GetValues(
	first Ordinal,
	last Ordinal,
) Sequential[V] {
	var array = v.GetIntrinsic()
	array = array[first-1 : last-1]
	var values = array_[V](array)
	return values
}

// Sequential[V] Methods

func (v array_[V]) IsEmpty() bool {
	var array = v.GetIntrinsic()
	return len(array) == 0
}

func (v array_[V]) GetSize() Ordinal {
	var array = v.GetIntrinsic()
	var size = Ordinal(len(array))
	return size
}

func (v array_[V]) AsArray() []V {
	return v.GetIntrinsic()
}

// Updatable[V] Methods

func (v array_[V]) SetValue(
	index Ordinal,
	value V,
) {
	var array = v.GetIntrinsic()
	array[index-1] = value
}

func (v array_[V]) SetValues(
	index Ordinal,
	values Sequential[V],
) {
	var array = v.GetIntrinsic()
	copy(array[index-1:], values.AsArray())
}

// PROTECTED INTERFACE

// Private Methods

// NOTE:
// The sortValues() method along with the mergeArrays() method sort the values
// in the specified Go array in place using an iterative merge sort along with
// the specified ranking function.  The algorithm is documented here:
//   - https://en.wikipedia.org/wiki/Merge_sort#Bottom-up_implementation
//
// This iterative approach saves on memory allocation by swapping between
// two Go arrays of the same size rather than allocating new Go arrays for
// each sub-array.  This results in stable O[nlog(n)] time and O[n] space
// performance.
func (v array_[V]) sortValues(
	values []V,
	ranker RankingFunction[V],
) {
	// Create a buffer Go array.
	var length = len(values)
	var buffer = make([]V, length)
	copy(buffer, values) // Make a copy of the original unsorted Go array.

	// Iterate through sub-array widths of 2, 4, 8, ... length.
	for width := 1; width < length; width *= 2 {

		// Split the buffer Go array into two Go arrays.
		for left := 0; left < length; left += width * 2 {

			// Find the middle (it must be less than length).
			var middle = left + width
			if middle > length {
				middle = length
			}

			// Find the right side (it must be less than length).
			var right = middle + width
			if right > length {
				right = length
			}

			// Sort and merge the sub-arrays.
			v.mergeArrays(
				buffer[left:middle],
				buffer[middle:right],
				values[left:right],
				ranker,
			)
		}

		// Swap the two Go arrays.
		buffer, values = values, buffer
	}

	// Synchronize the two Go arrays.
	copy(values, buffer) // Both Go arrays are now sorted.
}

func (v array_[V]) mergeArrays(
	left []V,
	right []V,
	merged []V,
	ranker RankingFunction[V],
) {
	var leftIndex = 0
	var leftLength = len(left)
	var rightIndex = 0
	var rightLength = len(right)
	var mergedIndex = 0
	var mergedLength = len(merged)

	// Work our way through filling the entire merged Go array.
	for mergedIndex < mergedLength {

		// Check to see if both left and right Go arrays still have values.
		if leftIndex < leftLength && rightIndex < rightLength {

			// Copy the next smallest value to the merged Go array.
			if ranker(left[leftIndex], right[rightIndex]) == LesserRank {
				merged[mergedIndex] = left[leftIndex]
				leftIndex++
			} else {
				merged[mergedIndex] = right[rightIndex]
				rightIndex++
			}

		} else if leftIndex < leftLength {
			// Copy the rest of the left Go array to the merged Go array.
			copy(merged[mergedIndex:], left[leftIndex:])
			leftIndex++

		} else {
			// Copy the rest of the right Go array to the merged Go array.
			copy(merged[mergedIndex:], right[rightIndex:])
			rightIndex++
		}
		mergedIndex++
	}
}

// Instance Structure

type array_[V any] []V

// Class Structure

type arrayClass_[V any] struct {
	// Declare the class constants.
}

// Class Reference

var arrayMap_ = map[string]any{}
var arrayMutex_ syn.Mutex

func arrayClass[V any]() *arrayClass_[V] {
	// Generate the name of the bound class type.
	var class *arrayClass_[V]
	var name = fmt.Sprintf("%T", class)

	// Check for an existing bound class type.
	arrayMutex_.Lock()
	var value = arrayMap_[name]
	switch actual := value.(type) {
	case *arrayClass_[V]:
		// This bound class type already exists.
		class = actual
	default:
		// Add a new bound class type.
		class = &arrayClass_[V]{
			// Initialize the class constants.
		}
		arrayMap_[name] = class
	}
	arrayMutex_.Unlock()

	// Return a reference to the bound class type.
	return class
}
