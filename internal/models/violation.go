package models

// Violation identifies a finding, source position and originating policy.
type Violation struct {
	Severity string
	Check    string
	Rule     string
	Path     string
	Pos      string
	Message  string
}
