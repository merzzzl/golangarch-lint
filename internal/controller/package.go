// Package controller coordinates architecture checks and instruction generation.
package controller

import (
	"errors"
	"go/ast"
	"go/parser"
	"go/token"
)

// Controller connects source selection, parsing, checks and documentation.
type Controller struct {
	parseFile func(*token.FileSet, string, any, parser.Mode) (*ast.File, error)
}

var (
	errFormatFile    = errors.New("format requires a regular file, not a symlink or special file")
	errConfigChanged = errors.New("config changed while formatting")
)

// New constructs independent actions without loading a configuration.
func New() *Controller {
	return &Controller{parseFile: parser.ParseFile}
}
