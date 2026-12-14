package controller

import (
	"go/ast"
	"go/parser"
	"go/token"
)

var (
	DocsCommandForTest = docsCommand
	PolicyForTest      = lintPolicy
	FormatFileForTest  = formatFile
)

func SetParserForTest(ctrl *Controller, parse func(*token.FileSet, string, any, parser.Mode) (*ast.File, error)) {
	ctrl.parseFile = parse
}
