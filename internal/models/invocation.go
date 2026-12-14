package models

// Invocation identifies the project and selected configuration for an action.
type Invocation struct {
	Root       string
	ConfigPath string
}
