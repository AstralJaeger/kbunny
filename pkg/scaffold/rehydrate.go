package scaffold

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/spf13/afero"
	"gopkg.in/yaml.v3"
)

type Helmfile struct {
	Repositories []struct {
		Name string `yaml:"name"`
		URL  string `yaml:"url"`
	} `yaml:"repositories"`
	Releases []struct {
		Name      string   `yaml:"name"`
		Namespace string   `yaml:"namespace"`
		Chart     string   `yaml:"chart"`
		Version   string   `yaml:"version"`
		Values    []string `yaml:"values"`
	} `yaml:"releases"`
}

func (s *Scaffolder) Rehydrate(deploymentPath string) error {
	baseDir := filepath.Join(deploymentPath, "base")
	helmfilePath := filepath.Join(baseDir, "helmfile.yaml")

	exists, err := s.exists(helmfilePath)
	if err != nil {
		return err
	}
	if !exists {
		return fmt.Errorf("helmfile.yaml not found at %s", helmfilePath)
	}

	data, err := afero.ReadFile(s.fs, helmfilePath)
	if err != nil {
		return fmt.Errorf("failed to read helmfile: %w", err)
	}

	var hf Helmfile
	if err := yaml.Unmarshal(data, &hf); err != nil {
		return fmt.Errorf("failed to parse helmfile: %w", err)
	}

	if len(hf.Releases) == 0 {
		return fmt.Errorf("no releases found in helmfile")
	}
	release := hf.Releases[0]

	opts := Options{
		Name:         release.Name,
		Namespace:    release.Namespace,
		ChartVersion: release.Version,
		LabelValues:  map[string]string{},
	}

	if idx := strings.Index(release.Chart, "/"); idx != -1 {
		repoPrefix := release.Chart[:idx]
		chartPath := release.Chart[idx+1:]

		foundRepo := false
		for _, r := range hf.Repositories {
			if r.Name == repoPrefix {
				opts.ChartRepoURL = r.URL
				opts.ChartName = chartPath
				opts.IsOCI = false
				foundRepo = true
				break
			}
		}

		if !foundRepo {
			// Assume OCI or full URL
			opts.IsOCI = true
			opts.ChartName = release.Chart
		}
	} else {
		opts.IsOCI = true
		opts.ChartName = release.Chart
	}

	fmt.Printf("Rehydrating chart %s version %s...\n", opts.ChartName, opts.ChartVersion)

	manifests, err := s.renderHelmManifests(opts)
	if err != nil {
		return fmt.Errorf("failed to render helm manifests: %w", err)
	}

	outputFile := filepath.Join(baseDir, "manifests", "rendered.manifests.yaml")
	if err := s.write(outputFile, manifests); err != nil {
		return fmt.Errorf("failed to write rendered manifests: %w", err)
	}

	return nil
}
