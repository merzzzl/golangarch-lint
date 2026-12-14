package models

// Rule pairs effective options with their originating configuration address.
type Rule[T any] struct {
	Options T
	Path    string
}
