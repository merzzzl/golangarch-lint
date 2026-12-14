package models

// SourceSet contains selected files relative to an absolute project root.
type SourceSet[L, F any] struct {
	Files map[string]*Selection[L, F]
	Root  string
}
