package scaffold

import (
	"fmt"
	"path/filepath"

	"github.com/AlecAivazis/survey/v2"
)

type helmHandler struct {
	typeName    string
	description string
	isOCI       bool
}

func newHelmHandler(typeName, description string, isOCI bool) *helmHandler {
	return &helmHandler{
		typeName:    typeName,
		description: description,
		isOCI:       isOCI,
	}
}

func init() {
	RegisterHandler(newHelmHandler("helm", "Render a Helm chart from a repository", false))
	RegisterHandler(newHelmHandler("helm-oci", "Render a Helm chart hosted in an OCI registry", true))
}

func (h *helmHandler) Type() string {
	return h.typeName
}

func (h *helmHandler) Description() string {
	return h.description
}

func (h *helmHandler) PromptInteractive(opts *Options) error {
	if h.isOCI {
		answers := struct {
			Chart   string
			Version string
		}{
			Chart:   opts.ChartName,
			Version: opts.ChartVersion,
		}

		qs := []*survey.Question{
			{Name: "chart", Prompt: &survey.Input{Message: "OCI Chart Reference:", Default: answers.Chart}},
			{Name: "version", Prompt: &survey.Input{Message: "Chart Version:", Default: answers.Version}},
		}

		if err := survey.Ask(qs, &answers); err != nil {
			return err
		}

		opts.ChartRepoName = ""
		opts.ChartRepoURL = ""
		opts.ChartName = answers.Chart
		opts.ChartVersion = answers.Version
		return nil
	}

	answers := struct {
		RepoName string
		RepoURL  string
		Chart    string
		Version  string
	}{
		RepoName: opts.ChartRepoName,
		RepoURL:  opts.ChartRepoURL,
		Chart:    opts.ChartName,
		Version:  opts.ChartVersion,
	}

	qs := []*survey.Question{
		{Name: "repoName", Prompt: &survey.Input{Message: "Chart Repo Name:", Default: answers.RepoName}},
		{Name: "repoURL", Prompt: &survey.Input{Message: "Chart Repo URL:", Default: answers.RepoURL}},
		{Name: "chart", Prompt: &survey.Input{Message: "Chart Name:", Default: answers.Chart}},
		{Name: "version", Prompt: &survey.Input{Message: "Chart Version:", Default: answers.Version}},
	}

	if err := survey.Ask(qs, &answers); err != nil {
		return err
	}

	opts.ChartRepoName = answers.RepoName
	opts.ChartRepoURL = answers.RepoURL
	opts.ChartName = answers.Chart
	opts.ChartVersion = answers.Version
	return nil
}

func (h *helmHandler) Scaffold(s *Scaffolder, baseDir string, opts Options) (map[string]string, error) {
	return runHelmScaffold(s, baseDir, opts, h.isOCI)
}

func runHelmScaffold(s *Scaffolder, baseDir string, opts Options, isOCI bool) (map[string]string, error) {
	files := make(map[string]string)
	data := opts
	data.IsOCI = isOCI

	contentK, err := s.render("templates/helmfile/kustomization.yaml.tpl", data)
	if err != nil {
		return nil, err
	}
	files[filepath.Join(baseDir, "kustomization.yaml")] = contentK

	contentH, err := s.render("templates/helmfile/helmfile.yaml.tpl", data)
	if err != nil {
		return nil, err
	}
	files[filepath.Join(baseDir, "helmfile.yaml")] = contentH

	var contentV string
	if data.ChartName != "" {
		fmt.Printf("Fetching default values for %s...\n", data.ChartName)
		vals, err := s.FetchHelmValues(data)
		if err != nil {
			return nil, fmt.Errorf("failed to fetch helm values: %w", err)
		}
		contentV = vals
	} else {
		fallback, err := s.render("templates/helmfile/values.yaml.tpl", data)
		if err != nil {
			return nil, err
		}
		contentV = fallback
	}
	files[filepath.Join(baseDir, "values.yaml")] = contentV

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
