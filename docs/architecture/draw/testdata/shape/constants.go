// Package shape holds representative source forms for the drawing reader.
package shape

// Color names a drawing color.
type Color string

// These strings exercise ordinary typed constant declarations.
const (
	Red   Color  = "red"
	Blue  Color  = "blue"
	Green Color  = "green"
	Other string = "not a Color"
)

// Level is a numbered position.
type Level int

// The omitted declarations inherit the previous typed expression.
const (
	Zero Level = iota
	One
	Two
)

// Shade exercises typing through a conversion rather than an explicit type.
type Shade string

// These mixed specs separate the converted name from an untyped sibling.
const (
	Warm, Code = Shade(`warm`), "w"
	Next, NextCode
	OtherShade = Level(3)
	AfterOther
)
