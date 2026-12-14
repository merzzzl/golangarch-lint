package models

import (
	"go/ast"
	"go/token"
)

// ASTInput shares parsed source files and their positions between checks.
type ASTInput struct {
	Fset  *token.FileSet
	Files map[string]*ast.File
	Root  string
}
