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
	uti "github.com/craterdog/go-missing-utilities/v7"
	syn "sync"
)

// CLASS INTERFACE

// Access Function

func CatalogClass[V any]() CatalogClassLike[V] {
	return catalogClass[V]()
}

// Constructor Methods

func (c *catalogClass_[V]) Catalog() CatalogLike[V] {
	var keys = map[Identifier]AssociationLike[Identifier, V]{}
	var associations = []AssociationLike[Identifier, V]{}
	var catalog = &catalog_[V]{
		keys_:         keys,
		associations_: associations,
	}
	return catalog
}

func (c *catalogClass_[V]) CatalogFromArray(
	associations []AssociationLike[Identifier, V],
) CatalogLike[V] {
	var catalog = c.Catalog()
	for _, association := range associations {
		var key = association.GetKey()
		var value = association.GetValue()
		catalog.SetValue(key, value)
	}
	return catalog
}

func (c *catalogClass_[V]) CatalogFromMap(
	associations map[Identifier]V,
) CatalogLike[V] {
	var catalog = c.Catalog()
	for key, value := range associations {
		catalog.SetValue(key, value)
	}
	return catalog
}

func (c *catalogClass_[V]) CatalogFromSequence(
	associations Sequential[AssociationLike[Identifier, V]],
) CatalogLike[V] {
	var array = associations.AsArray()
	var catalog = c.CatalogFromArray(array)
	return catalog
}

// Constant Methods

func (c *catalogClass_[V]) Ranker() RankingFunction[AssociationLike[Identifier, V]] {
	return c.ranker_
}

// Function Methods

func (c *catalogClass_[V]) Extract(
	catalog CatalogLike[V],
	keys Sequential[Identifier],
) CatalogLike[V] {
	var extracted = c.Catalog()
	var array = keys.AsArray()
	for _, key := range array {
		var value = catalog.GetValue(key)
		if uti.IsDefined(value) {
			extracted.SetValue(key, value)
		}
	}
	return extracted
}

func (c *catalogClass_[V]) Merge(
	first CatalogLike[V],
	second CatalogLike[V],
) CatalogLike[V] {
	var merged = c.CatalogFromSequence(first)
	var associations = second.AsArray()
	for _, association := range associations {
		var key = association.GetKey()
		var value = association.GetValue()
		merged.SetValue(key, value)
	}
	return merged
}

// INSTANCE INTERFACE

// Principal Methods

func (v *catalog_[V]) GetClass() CatalogClassLike[V] {
	return catalogClass[V]()
}

func (v *catalog_[V]) SortValues() {
	var catalogClass = catalogClass[V]()
	var ranker = catalogClass.ranker_
	var arrayClass = ArrayClass[AssociationLike[Identifier, V]]()
	var associations = arrayClass.Array(v.associations_)
	associations.SortValuesWithRanker(ranker)
	v.associations_ = associations.AsArray()
}

// Attribute Methods

// Associative[Identifier, V] Methods

func (v *catalog_[V]) GetKeys() Sequential[Identifier] {
	var size = len(v.keys_)
	var keys = make([]Identifier, size)
	var index int
	for key, _ := range v.keys_ {
		keys[index] = key
		index++
	}
	var arrayClass = ArrayClass[Identifier]()
	var array = arrayClass.Array(keys)
	return array
}

func (v *catalog_[V]) GetValue(
	key Identifier,
) V {
	var value V // Set the return value to its zero value.
	var association, keyExists = v.keys_[key]
	if keyExists {
		// Extract the value.
		value = association.GetValue()
	}
	return value
}

func (v *catalog_[V]) SetValue(
	key Identifier,
	value V,
) {
	var association, keyExists = v.keys_[key]
	if keyExists {
		// Update the value of the existing association in the catalog.
		association.SetValue(value)
	} else {
		// Add the new association to the catalog.
		var associationClass = AssociationClass[Identifier, V]()
		var association = associationClass.Association(key, value)
		v.keys_[key] = association
		var size = len(v.keys_)
		var associations = make([]AssociationLike[Identifier, V], size)
		copy(associations, v.associations_)
		associations[size-1] = association
		v.associations_ = associations
	}
}

// Sequential[AssociationLike[Identifier, V]] Methods

func (v *catalog_[V]) IsEmpty() bool {
	return len(v.associations_) == 0
}

func (v *catalog_[V]) GetSize() Ordinal {
	return Ordinal(uint64(len(v.associations_)))
}

func (v *catalog_[V]) AsArray() []AssociationLike[Identifier, V] {
	var size = len(v.associations_)
	var associations = make([]AssociationLike[Identifier, V], size)
	copy(associations, v.associations_)
	return associations
}

// PROTECTED INTERFACE

// Private Methods

// Instance Structure

type catalog_[V any] struct {
	// Declare the instance attributes.
	keys_         map[Identifier]AssociationLike[Identifier, V]
	associations_ []AssociationLike[Identifier, V]
}

// Class Structure

type catalogClass_[V any] struct {
	// Declare the class constants.
	ranker_ RankingFunction[AssociationLike[Identifier, V]]
}

// Class Reference

var catalogMap_ = map[string]any{}
var catalogMutex_ syn.Mutex

func catalogClass[V any]() *catalogClass_[V] {
	// Generate the name of the bound class type.
	var class *catalogClass_[V]
	var name = fmt.Sprintf("%T", class)

	// Check for an existing bound class type.
	catalogMutex_.Lock()
	var value = catalogMap_[name]
	switch actual := value.(type) {
	case *catalogClass_[V]:
		// This bound class type already exists.
		class = actual
	default:
		// Add a new bound class type.
		class = &catalogClass_[V]{
			// Initialize the class constants.
			ranker_: func(
				first AssociationLike[Identifier, V],
				second AssociationLike[Identifier, V],
			) Rank {
				var firstIdentifier = first.GetKey()
				var secondIdentifier = second.GetKey()
				switch {
				case firstIdentifier < secondIdentifier:
					return LesserRank
				case firstIdentifier > secondIdentifier:
					return GreaterRank
				default:
					return EqualRank
				}
			},
		}
		catalogMap_[name] = class
	}
	catalogMutex_.Unlock()

	// Return a reference to the bound class type.
	return class
}
