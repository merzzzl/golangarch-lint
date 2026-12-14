package models

// Selection records every matching layout and import policy for one source file.
type Selection[L, F any] struct {
	Imports   []Rule[F]
	Layouts   []Rule[L]
	Unmatched []string
}
