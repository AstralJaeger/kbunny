package scaffold

import (
	"bytes"
	"embed"
	"fmt"
	"os/exec"
	"path/filepath"
	"strings"
	"text/template"

	"kbunny/pkg/validator"

	"github.com/spf13/afero"
)

//go:embed templates
var templateFS embed.FS

type Options struct {
	Name          string
	Root          string
	Type          string // helm, raw
	Namespace     string
	Owner         string
	Team          string
	Service       string
	Tier          string
	Overlays      []string
	ChartRepoName string
	ChartRepoURL  string
	ChartName     string
	ChartVersion  string
	ExtraLabels   map[string]string
	LabelKeys     map[string]string // Configurable label keys
	Force         bool
	DryRun        bool
}

type Scaffolder struct {
	fs afero.Fs
}

func New(fs afero.Fs) *Scaffolder {
	return &Scaffolder{fs: fs}
}

func (s *Scaffolder) Scaffold(opts Options) error {
	// Validate
	if err := validator.ValidateSlug(opts.Owner); err != nil {
		return err
	}
	if err := validator.ValidateTier(opts.Tier); err != nil {
		return err
	}

	targetDir := filepath.Join(opts.Root, opts.Name)
	exists, err := s.exists(targetDir)
	if err != nil {
		return err
	}
	if exists && !opts.Force && !opts.DryRun {
		return fmt.Errorf("target directory %s already exists. use --force to overwrite", targetDir)
	}

	fmt.Printf("Scaffolding %s project in %s... (Type: %s)\n", opts.Name, targetDir, opts.Type)

	files := make(map[string]string)

	// Prepare template data
	data := opts

	// 1. Base
	baseDir := filepath.Join(targetDir, "base")

	handlers := map[string]func(string, Options) (map[string]string, error){
		"helm":     s.scaffoldHelm,
		"helmfile": s.scaffoldHelm,
		"raw":      s.scaffoldRaw,
	}

	handler, ok := handlers[opts.Type]
	if !ok {
		return fmt.Errorf("unknown type: %s", opts.Type)
	}

	baseFiles, err := handler(baseDir, data)
	if err != nil {
		return err
	}
	for k, v := range baseFiles {
		files[k] = v
	}

	// 2. Component Namespace
	nsDir := filepath.Join(targetDir, "components", "namespace")
	contentNs, err := s.render("templates/namespace/namespace.yaml.tpl", data)
	if err != nil {
		return err
	}
	files[filepath.Join(nsDir, "namespace.yaml")] = contentNs

	contentNsK, err := s.render("templates/namespace/kustomization.yaml.tpl", data)
	if err != nil {
		return err
	}
	files[filepath.Join(nsDir, "kustomization.yaml")] = contentNsK

	// 3. Overlays
	for _, ov := range opts.Overlays {
		ovDir := filepath.Join(targetDir, "overlays", ov)
		contentOv, err := s.render("templates/overlay/kustomization.yaml.tpl", data)
		if err != nil {
			return err
		}
		files[filepath.Join(ovDir, "kustomization.yaml")] = contentOv
	}

	// 4. Root README
	contentRead, err := s.render("templates/README.md.tpl", data)
	if err != nil {
		return err
	}
	files[filepath.Join(targetDir, "README.md")] = contentRead

	// Write files
	if opts.DryRun {
		for path := range files {
			fmt.Printf("(Dry-run) would write %s\n", path)
		}
	} else {
		for path, content := range files {
			if err := s.write(path, content); err != nil {
				return err
			}
		}
	}

	return nil
}

func (s *Scaffolder) render(tmplPath string, data interface{}) (string, error) {
	t, err := template.ParseFS(templateFS, tmplPath)
	if err != nil {
		return "", fmt.Errorf("failed to parse template %s: %w", tmplPath, err)
	}

	var buf strings.Builder
	if err := t.Execute(&buf, data); err != nil {
		return "", fmt.Errorf("failed to execute template %s: %w", tmplPath, err)
	}
	return buf.String(), nil
}

func (s *Scaffolder) write(path string, content string) error {
	if err := s.fs.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return err
	}
	return afero.WriteFile(s.fs, path, []byte(content), 0644)
}

func (s *Scaffolder) exists(path string) (bool, error) {
	exists, err := afero.Exists(s.fs, path)
	if err != nil {
		return false, err
	}
	return exists, nil
}

func (s *Scaffolder) scaffoldHelm(baseDir string, data Options) (map[string]string, error) {
	files := make(map[string]string)

	// kustomization wrapper
	contentK, err := s.render("templates/helmfile/kustomization.yaml.tpl", data)
	if err != nil {
		return nil, err
	}
	files[filepath.Join(baseDir, "kustomization.yaml")] = contentK

	// helmfile
	contentH, err := s.render("templates/helmfile/helmfile.yaml.tpl", data)
	if err != nil {
		return nil, err
	}
	files[filepath.Join(baseDir, "helmfile.yaml")] = contentH

	// values
	var contentV string
	if data.ChartName != "" {
		fmt.Printf("Fetching default values for %s...\n", data.ChartName)
		vals, err := s.fetchHelmValues(data)
		if err != nil {
			return nil, fmt.Errorf("failed to fetch helm values: %w", err)
		}
		contentV = vals
	} else {
		// fallback to empty template if no chart specified
		c, err := s.render("templates/helmfile/values.yaml.tpl", data)
		if err != nil {
			return nil, err
		}
		contentV = c
	}
	files[filepath.Join(baseDir, "values.yaml")] = contentV

	// Rendered Manifests (optional but requested)
	if data.ChartName != "" && data.ChartVersion != "" {
		if data.ChartRepoURL != "" {
			fmt.Printf("Rendering helm manifests from %s/%s...\n", data.ChartRepoURL, data.ChartName)
		} else {
			fmt.Printf("Rendering helm manifests from %s...\n", data.ChartName)
		}

		manifests, err := s.renderHelmManifests(data)
		if err != nil {
			return nil, fmt.Errorf("failed to render helm manifests: %w", err)
		}
		files[filepath.Join(baseDir, "manifests", "rendered.manifests.yaml")] = manifests
	}

	return files, nil
}

func (s *Scaffolder) fetchHelmValues(opts Options) (string, error) {
	// helm show values [CHART] [flags]
	args := []string{"show", "values", opts.ChartName}
	if opts.ChartVersion != "" {
		args = append(args, "--version", opts.ChartVersion)
	}
	if opts.ChartRepoURL != "" {
		args = append(args, "--repo", opts.ChartRepoURL)
	}

	cmd := exec.Command("helm", args...)
	var stdout bytes.Buffer
	var stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("helm show values failed: %s", stderr.String())
	}
	return stdout.String(), nil
}

func (s *Scaffolder) renderHelmManifests(opts Options) (string, error) {
	// helm template [RELEASE] [CHART] [flags]
	// Using Service name as Release name
	args := []string{"template", opts.Service, opts.ChartName, "--version", opts.ChartVersion}
	if opts.ChartRepoURL != "" {
		args = append(args, "--repo", opts.ChartRepoURL)
	}
	if opts.Namespace != "" {
		args = append(args, "--namespace", opts.Namespace)
	}
	args = append(args, "--include-crds")

	cmd := exec.Command("helm", args...)
	var stdout bytes.Buffer
	var stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("helm template failed: %s", stderr.String())
	}
	return stdout.String(), nil
}

func (s *Scaffolder) scaffoldRaw(baseDir string, data Options) (map[string]string, error) {
	files := make(map[string]string)

	contentK, err := s.render("templates/raw/kustomization.yaml.tpl", data)
	if err != nil {
		return nil, err
	}
	files[filepath.Join(baseDir, "kustomization.yaml")] = contentK

	manifestsDir := filepath.Join(baseDir, "manifests")
	contentR, err := s.render("templates/raw/README.md.tpl", data)
	if err != nil {
		return nil, err
	}
	files[filepath.Join(manifestsDir, "README.md")] = contentR

	contentD, err := s.render("templates/raw/deployment.yaml.tpl", data)
	if err != nil {
		return nil, err
	}
	files[filepath.Join(manifestsDir, "deployment.yaml")] = contentD

	return files, nil
}
