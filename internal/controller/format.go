package controller

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/merzzzl/golangarch-lint/internal/config"
)

// Format atomically replaces a document loaded and validated by the caller.
func (*Controller) Format(cfg *config.Config, document config.LoadMetadata) (string, error) {
	formatted, err := cfg.Format(document.Data)
	if err != nil {
		return "", fmt.Errorf("formatting configuration: %w", err)
	}

	if err := formatFile(document.Path, document.Data, formatted); err != nil {
		return "", err
	}

	return document.Path, nil
}

func formatFile(filename string, original, formatted []byte) (failure error) {
	info, err := os.Lstat(filename)
	if err != nil {
		return fmt.Errorf("examining config: %w", err)
	}

	if !info.Mode().IsRegular() {
		return fmt.Errorf("%w: %s", errFormatFile, filename)
	}

	if bytes.Equal(original, formatted) {
		return nil
	}

	temp, err := os.CreateTemp(filepath.Dir(filename), ".golangarch-format-*")
	if err != nil {
		return fmt.Errorf("creating config temporary file: %w", err)
	}
	defer func() {
		if closeErr := temp.Close(); closeErr != nil && !errors.Is(closeErr, os.ErrClosed) {
			failure = errors.Join(failure, fmt.Errorf("closing config temporary file: %w", closeErr))
		}

		if removeErr := os.Remove(temp.Name()); removeErr != nil && !errors.Is(removeErr, os.ErrNotExist) {
			failure = errors.Join(failure, fmt.Errorf("removing config temporary file: %w", removeErr))
		}
	}()

	if modeErr := temp.Chmod(info.Mode().Perm()); modeErr != nil {
		return fmt.Errorf("setting config permissions: %w", modeErr)
	}

	if _, writeErr := temp.Write(formatted); writeErr != nil {
		return fmt.Errorf("writing formatted config: %w", writeErr)
	}

	if syncErr := temp.Sync(); syncErr != nil {
		return fmt.Errorf("syncing formatted config: %w", syncErr)
	}

	if closeErr := temp.Close(); closeErr != nil {
		return fmt.Errorf("closing formatted config: %w", closeErr)
	}

	current, err := os.ReadFile(filename)
	if err != nil {
		return fmt.Errorf("re-reading config before replace: %w", err)
	}

	if !bytes.Equal(current, original) {
		return fmt.Errorf("%w: %s", errConfigChanged, filename)
	}

	if renameErr := os.Rename(temp.Name(), filename); renameErr != nil {
		return fmt.Errorf("replacing config: %w", renameErr)
	}

	return nil
}
