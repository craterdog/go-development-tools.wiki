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
	mat "math"
)

// CLASS INTERFACE

// Access Function

func AngleClass() AngleClassLike {
	return angleClass()
}

// Constructor Methods

func (c *angleClass_) Angle(
	intrinsic float64,
) AngleLike {
	var angle = angle_(intrinsic)
	return angle
}

func (c *angleClass_) AngleFromString(
	value string,
) AngleLike {
	var angle AngleLike
	switch value {
	case "pi", "π":
		angle = c.pi_
	case "tau", "τ":
		angle = c.tau_
	default:
		var message = fmt.Sprintf(
			"Attempted to construct an angle from an invalid string: %v",
			value,
		)
		panic(message)
	}
	return angle
}

// Constant Methods

func (c *angleClass_) Pi() AngleLike {
	return c.pi_
}

func (c *angleClass_) Tau() AngleLike {
	return c.tau_
}

// Function Methods

func (c *angleClass_) Sine(
	angle AngleLike,
) float64 {
	return mat.Sin(angle.GetIntrinsic())
}

func (c *angleClass_) Cosine(
	angle AngleLike,
) float64 {
	return mat.Cos(angle.GetIntrinsic())
}

func (c *angleClass_) Tangent(
	angle AngleLike,
) float64 {
	return mat.Tan(angle.GetIntrinsic())
}

// INSTANCE INTERFACE

// Principal Methods

func (v angle_) GetClass() AngleClassLike {
	return angleClass()
}

func (v angle_) GetIntrinsic() float64 {
	return float64(v)
}

func (v angle_) IsZero() bool {
	return v == 0
}

// Attribute Methods

// Angular Methods

func (v angle_) AsNormalized() AngleLike {
	var angleClass = angleClass()
	var angle = angleClass.normalizeValue(v.GetIntrinsic())
	return angle_(angle)
}

func (v angle_) InUnits(
	units Units,
) float64 {
	var total float64
	var angleClass = angleClass()
	var base = angleClass.Tau().GetIntrinsic()
	switch units {
	case Degrees:
		total = 360.0
	case Radians:
		total = base
	case Gradians:
		total = 400.0
	default:
		panic("Unknown units for an angle.")
	}
	var angle = total * v.GetIntrinsic() / base
	return angle
}

func (v angle_) GetParts() (
	x float64,
	y float64,
) {
	x = mat.Cos(v.GetIntrinsic())
	y = mat.Sin(v.GetIntrinsic())
	return
}

// PROTECTED INTERFACE

// Private Methods

func (c *angleClass_) normalizeValue(value float64) float64 {
	var tau = c.tau_.GetIntrinsic()
	if value <= -tau || value >= tau {
		// Normalize the value to the range (-τ..τ).
		value = mat.Remainder(value, tau)
	}
	if value == -0 {
		// This is annoying so fix it!
		value = 0
	}
	if value < 0.0 {
		// Normalize the value to the range [0..τ).
		value = value + tau
	}
	return value
}

// Instance Structure

type angle_ float64

// Class Structure

type angleClass_ struct {
	// Declare the class constants.
	pi_  AngleLike
	tau_ AngleLike
}

// Class Reference

func angleClass() *angleClass_ {
	return angleClassReference_
}

var angleClassReference_ = &angleClass_{
	// Initialize the class constants.
	pi_:  angle_(mat.Pi),
	tau_: angle_(2.0 * mat.Pi),
}
