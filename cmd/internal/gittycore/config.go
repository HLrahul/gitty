package gittycore

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// ReadConfig parses the .gitty/config file returning a key-value map
func ReadConfig(repoRoot string) (map[string]string, error) {
	configPath := filepath.Join(repoRoot, ".gitty", "config")
	config := make(map[string]string)

	file, err := os.Open(configPath)
	if err != nil {
		if os.IsNotExist(err) {
			return config, nil // Return empty config if file doesn't exist
		}
		return nil, err
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		// Skip empty lines and comments
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		parts := strings.SplitN(line, "=", 2)
		if len(parts) == 2 {
			config[strings.TrimSpace(parts[0])] = strings.TrimSpace(parts[1])
		}
	}

	return config, scanner.Err()
}

// WriteConfig saves the key-value map to .gitty/config
func WriteConfig(repoRoot string, config map[string]string) error {
	configPath := filepath.Join(repoRoot, ".gitty", "config")

	file, err := os.Create(configPath)
	if err != nil {
		return err
	}
	defer file.Close()

	for k, v := range config {
		_, err := fmt.Fprintf(file, "%s=%s\n", k, v)
		if err != nil {
			return err
		}
	}

	return nil
}
