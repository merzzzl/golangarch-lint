package config

import (
	"fmt"
	"os"
	"path/filepath"
)

func readConfig(root, configPath string) (data []byte, resolved string, failure error) {
	if configPath == "" {
		for _, name := range []string{".golangarch.yml", ".golangarch.yaml"} {
			candidate := filepath.Join(root, name)
			if _, err := os.Stat(candidate); err == nil {
				configPath = candidate

				break
			} else if !os.IsNotExist(err) {
				return nil, "", fmt.Errorf("finding config: %w", err)
			}
		}

		if configPath == "" {
			return nil, "", ErrConfigNotFound
		}
	}

	filename, err := filepath.Abs(configPath)
	if err != nil {
		return nil, "", fmt.Errorf("resolving config path: %w", err)
	}

	data, err = os.ReadFile(filename)
	if err != nil {
		return nil, "", fmt.Errorf("reading config: %w", err)
	}

	return data, filename, nil
}
