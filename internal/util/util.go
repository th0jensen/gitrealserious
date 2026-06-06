package util

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/th0jensen/gitrealserious/internal/config"
)

func getHomeDir() (string, error) {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("failed to get home directory: %w", err)
	}

	searchPath := filepath.Join(homeDir, "/")
	return searchPath, nil
}

func LoadRepos() ([]string, error) {
	cfg, err := config.Load()
	if err == nil {
		return cfg.Repos, nil
	}

	rootPath, err := getHomeDir()
	if err != nil {
		return nil, fmt.Errorf("failed to get home directory: %w", err)
	}

	repos, err := findGitRepos(rootPath)
	if err != nil {
		return nil, fmt.Errorf("failed while searching for repos: %w", err)
	}

	newCfg := config.Config{
		Base:  rootPath,
		Repos: repos,
	}

	if err := config.Save(&newCfg); err != nil {
		return nil, fmt.Errorf("failed to save config: %w", err)
	}

	return newCfg.Repos, nil
}

func findGitRepos(root string) ([]string, error) {
	var repos []string

	skipDirs := map[string]bool{
		"node_modules": true,
		"vendor":       true,
		".cargo":       true,
		".rustup":      true,
		".cache":       true,
	}

	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}

		if d.IsDir() {
			if skipDirs[d.Name()] {
				return filepath.SkipDir
			}

			if d.Name() == ".git" {
				repos = append(repos, filepath.Dir(path))
				return filepath.SkipDir
			}
		}
		return nil
	})

	return repos, err
}
