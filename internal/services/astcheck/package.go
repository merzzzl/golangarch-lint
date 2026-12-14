// Package astcheck checks dependencies between configured architecture layers.
package astcheck

import (
	"errors"
	"go/ast"
	"go/token"

	"github.com/merzzzl/golangarch-lint/internal/models"
	"golang.org/x/tools/go/callgraph"
	"golang.org/x/tools/go/packages"
	"golang.org/x/tools/go/ssa"
	"golang.org/x/tools/go/types/typeutil"
)

// Service checks layer dependencies using syntax and conservative call targets.
type Service struct {
	load  func(*packages.Config, ...string) ([]*packages.Package, error)
	rules []models.ASTRule
}

// flow tracks open inputs independently of VTA's concrete candidates.
type flow struct {
	graph   *callgraph.Graph
	stores  map[ssa.Value][]ssa.Value
	results map[*ssa.Function][][]ssa.Value
	targets map[ssa.CallInstruction][]*ssa.Function
	nodes   map[flowValue]*flowNode
	fields  typeutil.Map
}

type flowValue struct {
	value  ssa.Value
	result int
}

type flowNode struct {
	users    []*flowNode
	expanded bool
	unknown  bool
}

type hint struct {
	group    *ast.CommentGroup
	failure  string
	packages []string
}

type policy struct {
	members map[string]int
	rules   []models.ASTRule
}

type snapshot struct {
	policy   *policy
	fset     *token.FileSet
	report   *models.Report
	seen     map[string]bool
	hints    map[*ast.CallExpr]*hint
	root     string
	module   string
	packages []*packages.Package
}

type listedPackage struct {
	Module     *listedModule `json:"module"`
	Dir        string        `json:"dir"`
	ImportPath string        `json:"importPath"`
	GoFiles    []string      `json:"goFiles"`
	CgoFiles   []string      `json:"cgoFiles"`
}

type listedModule struct {
	Path string `json:"path"`
}

var (
	errCallAnalysis = errors.New("AST call analysis failed")
	errMembership   = errors.New("ambiguous layer membership")
)

// New constructs the optional AST dependency checker.
func New(rules []models.ASTRule) *Service {
	return &Service{rules: rules, load: packages.Load}
}

// Run appends layer dependency findings for the selected project.
func (s *Service) Run(root string, report *models.Report) error { return s.runChecks(root, report) }
