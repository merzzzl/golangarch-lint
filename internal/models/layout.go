package models

// Layout contains validated selectors and optional declaration limits.
type Layout struct {
	Layout  *[]Layout
	Types   *Patterns
	Vars    *Patterns
	Consts  *Patterns
	Funcs   *Patterns
	For     Patterns
	Exclude Patterns
}
