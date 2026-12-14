package models

// ASTRule assigns packages to a named layer and lists permitted dependencies.
type ASTRule struct {
	Name    string
	For     Patterns
	Depends Patterns
}
