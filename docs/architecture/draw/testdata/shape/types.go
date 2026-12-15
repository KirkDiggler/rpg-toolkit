// Package shape holds representative source forms for the drawing reader.
package shape

import "net/url"

// Box gives the reader a parameterized type to print.
type Box[T any] struct{}

// Record exercises grouped, embedded, and generic fields.
type Record struct {
	A, B int
	*url.URL
	Values map[string][]*Box[int]
	Box[string]
}

// Enabled exercises the spelling of method signatures.
type Enabled interface {
	Ready() bool
	Send(n int, v ...string) (ok bool, err error)
}
