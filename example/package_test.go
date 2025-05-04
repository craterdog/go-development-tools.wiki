/*
................................................................................
.    Copyright (c) 2009-2025 Crater Dog Technologies.  All Rights Reserved.    .
................................................................................
.  DO NOT ALTER OR REMOVE COPYRIGHT NOTICES OR THIS FILE HEADER.               .
.                                                                              .
.  This code is free software; you can redistribute it and/or modify it under  .
.  the terms of The MIT License (MIT), as published by the Open Source         .
.  Initiative. (See https://opensource.org/license/MIT)                        .
................................................................................
*/

package example_test

import (
	exa "example"
	fmt "fmt"
	ass "github.com/stretchr/testify/assert"
	mat "math"
	tes "testing"
)

func TestQuickExample(t *tes.T) {
	// Retrieve an abstract reference to a concrete class.
	var arrayClass = exa.ArrayClass[string]()

	// Construct an instance of the class.
	var array = arrayClass.Array(
		[]string{
			"alpha",
			"beta",
			"gamma",
			"delta",
		},
	)

	// Call a method on the instance.
	array.SortValuesWithRanker(
		func(
			first string,
			second string,
		) exa.Rank {
			switch {
			case first < second:
				return exa.LesserRank
			case first > second:
				return exa.GreaterRank
			default:
				return exa.EqualRank
			}
		},
	)
	fmt.Printf("array: %q\n", array)
}

func TestTypeExamples(t *tes.T) {
	// Try out identifiers.
	var identifier exa.Identifier = "Gopher"
	var language = identifier[0:2]

	// Try out ordinals.
	var ordinal exa.Ordinal = 5
	var six = ordinal + 1

	fmt.Printf("%v %v %v\n", language, identifier, six)
}

func TestAngleClassExamples(t *tes.T) {
	// Retrieve the angle class using the class access function.
	var angleClass = exa.AngleClass()

	// Retrieve the class constants using the class constant methods.
	var pi = angleClass.Pi()
	var tau = angleClass.Tau()

	// Call the class function methods.
	var cosineOfTau = angleClass.Cosine(tau)
	var piOverTwo = angleClass.Angle(pi.GetIntrinsic() / 2.0)
	var sineOfPiOverTwo = angleClass.Sine(piOverTwo)
	var piOverThree = angleClass.Angle(pi.GetIntrinsic() / 3.0)
	var tangentOfPiOverThree = angleClass.Tangent(piOverThree)
	fmt.Printf(
		"cosine of tau: %f, sine of pi/2: %f, tangent of pi/3: %f\n",
		cosineOfTau,
		sineOfPiOverTwo,
		tangentOfPiOverThree,
	)
}

func TestAngleInstanceExamples(t *tes.T) {
	// Retrieve the angle class using the class access function.
	var angleClass = exa.AngleClass()

	// Retrieve a class constant using a class method.
	var pi = angleClass.Pi()

	// Call the principal instance methods on the constant.
	var class = pi.GetClass()
	var intrinsic = pi.GetIntrinsic()
	var isZero = pi.IsZero()
	fmt.Printf(
		"class: %T, instrinsic: %f, is zero: %v\n",
		class,
		intrinsic,
		isZero,
	)
}

func TestAngularAspectExamples(t *tes.T) {
	// Retrieve the angle class using the class access function.
	var angleClass = exa.AngleClass()

	// Create an instance of an angle using a class constructor method.
	var angle = angleClass.Angle(-mat.Pi / 2.0)

	// Call some instance methods on the angle.
	var normalized = angle.AsNormalized()
	var degrees = angle.InUnits(exa.Degrees)
	var radians = angle.InUnits(exa.Radians)
	var x, y = angle.GetParts()
	fmt.Printf(
		"normalized: %f, degrees: %f, radians: %f, x: %f, y: %f\n",
		normalized,
		degrees,
		radians,
		x,
		y,
	)
}

func TestArrayClassExamples(t *tes.T) {
	// Retrieve the array class using the class access function.
	var arrayClass = exa.ArrayClass[string]()

	// Create a couple instances of arrays using a class constructor method.
	var first = arrayClass.Array(
		[]string{
			"alpha",
			"beta",
		},
	)
	var second = arrayClass.Array(
		[]string{
			"gamma",
			"delta",
		},
	)

	// Call the class function method to merge the two arrays into a third array.
	var merged = arrayClass.Merge(first, second)
	fmt.Printf("merged: %q\n", merged)
}

func TestArrayConstructors(t *tes.T) {
	var arrayClass = exa.ArrayClass[int64]()
	arrayClass.ArrayWithSize(5)
	var sequence = arrayClass.Array([]int64{1, 2, 3})
	var array = arrayClass.ArrayFromSequence(sequence)
	ass.Equal(t, sequence.AsArray(), array.AsArray())
}
