// Command golangarch-lint formats policies, generates guidance and checks architecture.
package main

import (
	"cmp"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/merzzzl/golangarch-lint/internal/config"
	"github.com/merzzzl/golangarch-lint/internal/controller"
	"github.com/merzzzl/golangarch-lint/internal/models"
)

func main() {
	const (
		exitOperational = 2
		exitViolation   = 1
		docsMode        = 0o600
	)

	args, stdout, stderr := os.Args[1:], os.Stdout, os.Stderr

	const usage = `Usage: golangarch-lint [--format] [--docs] [--lint] [--config path] [root]
       golangarch-lint --help

  --format       Format the selected YAML configuration in place.
  --docs         Generate GOLANGARCH.md from the configuration.
  --lint         Check the project and print a text report.
  --config path  Select a configuration (relative paths use the working directory).
  --help         Show this help without loading a configuration.

Actions run once in order: format, docs, lint. Root defaults to ".".
Use double-dash flags before root. No selected action shows help.
Exit codes: 0 success/help/warnings, 1 lint violations, 2 operational error.
`

	fail := func(message string) {
		_, _ = fmt.Fprintln(stderr, message)
		_, _ = fmt.Fprint(stderr, usage)

		os.Exit(exitOperational)
	}
	root := "."
	configPath := ""
	doFormat, doDocs, doLint, help, rootSeen := false, false, false, false, false

	for i := 0; i < len(args); i++ {
		arg := args[i]
		if !strings.HasPrefix(arg, "--") {
			if strings.HasPrefix(arg, "-") || rootSeen {
				fail("invalid argument: " + arg)
			}

			root, rootSeen = arg, true

			continue
		}

		if rootSeen {
			fail("flags must precede root: " + arg)
		}

		name, value, assigned := strings.Cut(arg, "=")
		if name == "--config" {
			if !assigned {
				i++
				if i >= len(args) {
					fail("--config requires a path")
				}

				value = args[i]
			}

			if value == "" || strings.ContainsAny(value, "\r\n") {
				fail("--config requires a nonempty single-line path")
			}

			configPath = value

			continue
		}

		var destination *bool

		switch name {
		case "--format":
			destination = &doFormat
		case "--docs":
			destination = &doDocs
		case "--lint":
			destination = &doLint
		case "--help":
			destination = &help
		default:
			fail("unknown flag: " + name)
		}

		enabled := true

		if assigned {
			var err error

			enabled, err = strconv.ParseBool(value)
			if err != nil {
				fail("invalid boolean flag: " + arg)
			}
		}

		*destination = enabled
	}

	if help || (!doFormat && !doDocs && !doLint) {
		if _, err := fmt.Fprint(stdout, usage); err != nil {
			_, _ = fmt.Fprintln(stderr, err)

			os.Exit(exitOperational)
		}

		return
	}

	root, err := filepath.Abs(root)
	if err != nil {
		_, _ = fmt.Fprintln(stderr, err)

		os.Exit(exitOperational)
	}

	var document config.LoadMetadata

	cfg, err := config.Load(root, configPath, config.LoadOptions{Raw: doFormat, Metadata: &document})
	if err != nil {
		if doFormat {
			fail("format error: " + err.Error())
		}

		_, _ = fmt.Fprintf(stderr, "config error: %v\n", err)

		os.Exit(exitOperational)
	}

	if validationErr := cfg.Validate(); validationErr != nil {
		if doFormat {
			fail("format error: " + validationErr.Error())
		}

		_, _ = fmt.Fprintf(stderr, "config error: %v\n", validationErr)

		os.Exit(exitOperational)
	}

	ctrl := controller.New()
	invocation := models.Invocation{Root: root, ConfigPath: configPath}

	if doFormat {
		formattedPath, formatErr := ctrl.Format(cfg, document)
		if formatErr != nil {
			fail("format error: " + formatErr.Error())
		}

		if _, writeErr := fmt.Fprintf(stdout, "Configuration formatted at %s\n", formattedPath); writeErr != nil {
			fail(writeErr.Error())
		}
	}

	if !doDocs && !doLint {
		return
	}

	if doFormat {
		// Docs/lint need the effective module-aware policy after raw formatting.
		cfg, err = config.Load(root, configPath)
		if err != nil {
			_, _ = fmt.Fprintf(stderr, "config error: %v\n", err)

			os.Exit(exitOperational)
		}

		if validationErr := cfg.Validate(); validationErr != nil {
			_, _ = fmt.Fprintf(stderr, "config error: %v\n", validationErr)

			os.Exit(exitOperational)
		}
	}

	if doDocs {
		markdown, docsErr := ctrl.Docs(cfg, invocation)
		if docsErr != nil {
			fail(docsErr.Error())
		}

		target := filepath.Join(root, "GOLANGARCH.md")

		outputRoot, err := os.OpenRoot(root)
		if err != nil {
			fail(err.Error())
		}

		writeErr := outputRoot.WriteFile("GOLANGARCH.md", []byte(markdown), docsMode)
		if writeErr == nil {
			writeErr = outputRoot.Chmod("GOLANGARCH.md", docsMode)
		}

		if err := errors.Join(writeErr, outputRoot.Close()); err != nil {
			fail(err.Error())
		}

		if _, err := fmt.Fprintf(stdout, "GOLANGARCH.md generated at %s\n", target); err != nil {
			_, _ = fmt.Fprintln(stderr, err)

			os.Exit(exitOperational)
		}
	}

	if !doLint {
		return
	}

	report := &models.Report{Violations: []models.Violation{}, Count: 0, WarningCount: 0}
	if err := ctrl.Lint(root, cfg, report); err != nil {
		_, _ = fmt.Fprintf(stderr, "error: %v\n", err)

		os.Exit(exitOperational)
	}

	for i := range report.Violations {
		if report.Violations[i].Severity == "warning" {
			report.WarningCount++
		} else {
			report.Violations[i].Severity = "error"
			report.Count++
		}
	}

	slices.SortFunc(report.Violations, func(a, b models.Violation) int {
		if a.Path != b.Path {
			return cmp.Compare(a.Path, b.Path)
		}

		if a.Pos != b.Pos {
			return cmp.Compare(a.Pos, b.Pos)
		}

		if a.Check != b.Check {
			return cmp.Compare(a.Check, b.Check)
		}

		return cmp.Compare(a.Message, b.Message)
	})

	for _, v := range report.Violations {
		if _, err := fmt.Fprintf(stdout, "%s: %s [%s] %s\n", v.Pos, v.Severity, v.Check, v.Message); err != nil {
			_, _ = fmt.Fprintln(stderr, err)

			os.Exit(exitOperational)
		}
	}

	if _, err := fmt.Fprintf(stdout, "%d error(s), %d warning(s)\n", report.Count, report.WarningCount); err != nil {
		_, _ = fmt.Fprintln(stderr, err)

		os.Exit(exitOperational)
	}

	if report.Count > 0 {
		os.Exit(exitViolation)
	}
}
