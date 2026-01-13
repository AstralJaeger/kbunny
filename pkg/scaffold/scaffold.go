package scaffold

import (
	"embed"
	"fmt"
	"path/filepath"
	"strings"
	"text/template"

	"kbunny/pkg/config"

	"github.com/spf13/afero"
)

//go:embed templates
var templateFS embed.FS

type Options struct {
	Name          string
	Root          string
	Type          string // manifests, helm, helm-oci
	Namespace     string
	Overlays      []string
	ChartRepoName string
	ChartRepoURL  string
	ChartName     string
	ChartVersion  string
	ExtraLabels   map[string]string // Deprecated: Use Labels and LabelValues
	Labels        []config.LabelDefinition
	LabelValues   map[string]string
	Force         bool
	DryRun        bool
	IsOCI         bool // true when chart type is helm-oci
}

type Scaffolder struct {
	fs   afero.Fs
	helm HelmRunner
}

func New(fs afero.Fs) *Scaffolder {
	return &Scaffolder{fs: fs, helm: &execHelmRunner{}}
}

// SetHelmRunner overrides the default helm runner. Primarily used in tests.
func (s *Scaffolder) SetHelmRunner(r HelmRunner) {
	s.helm = r
}

func (s *Scaffolder) Scaffold(opts Options) error {
	typeName := opts.Type
	if typeName == "" {
		defaultType, err := DefaultHandlerType()
		if err != nil {
			return err
		}
		typeName = defaultType
	}

	canonicalType, err := ResolveHandlerType(typeName)
	if err != nil {
		return err
	}
	opts.Type = canonicalType

	handler, err := GetHandler(canonicalType)
	if err != nil {
		return err
	}

	// Validate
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

	baseFiles, err := handler.Scaffold(s, baseDir, data)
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

func (s *Scaffolder) fetchHelmValues(opts Options) (string, error) {
	if s.helm == nil {
		s.helm = &execHelmRunner{}
	}

	isOCI := opts.IsOCI

	args := []string{"show", "values"}
	if isOCI {
		args = append(args, opts.ChartName)
		// OCI charts: no repo flag
		if opts.ChartVersion != "" {
			args = append(args, "--version", opts.ChartVersion)
		}
	} else {
		args = append(args, opts.ChartName)
		if opts.ChartVersion != "" {
			args = append(args, "--version", opts.ChartVersion)
		}
		if opts.ChartRepoURL != "" {
			args = append(args, "--repo", opts.ChartRepoURL)
		}
	}

	stdout, stderr, err := s.helm.Run(args...)
	if err != nil {
		return "", fmt.Errorf("helm show values failed: %s", stderr)
	}
	return stdout, nil
}

func (s *Scaffolder) renderHelmManifests(opts Options) (string, error) {
	// helm template [RELEASE] [CHART] [flags]
	// Using mapped service label or Name as Release name
	releaseName := opts.Name
	if val, ok := opts.LabelValues["service"]; ok && val != "" {
		releaseName = val
	}

	if s.helm == nil {
		s.helm = &execHelmRunner{}
	}

	isOCI := opts.IsOCI

	args := []string{"template", releaseName, opts.ChartName}
	if opts.ChartVersion != "" {
		args = append(args, "--version", opts.ChartVersion)
	}
	if !isOCI && opts.ChartRepoURL != "" {
		args = append(args, "--repo", opts.ChartRepoURL)
	}
	if opts.Namespace != "" {
		args = append(args, "--namespace", opts.Namespace)
	}
	args = append(args, "--include-crds")

	stdout, stderr, err := s.helm.Run(args...)
	if err != nil {
		return "", fmt.Errorf("helm template failed: %s", stderr)
	}
	return stdout, nil
}
