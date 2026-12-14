package models

// PackageRule selects packages and restricts their layout and imports.
type PackageRule struct {
	Layout  *[]Layout
	For     Patterns
	Exclude Patterns
	Imports Patterns
}
