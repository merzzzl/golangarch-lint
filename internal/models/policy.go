package models

// Policy is the validated, module-expanded input shared by checking services.
type Policy struct {
	Version string
	Rules   []PackageRule
	AST     []ASTRule
}
