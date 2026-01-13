package scaffold

import "path/filepath"

type manifestsHandler struct{}

func init() {
	RegisterHandler(&manifestsHandler{})
	RegisterHandlerAlias("raw", "manifests")
	RegisterHandlerAlias("kustomize", "manifests")
}

func (h *manifestsHandler) Type() string {
	return "manifests"
}

func (h *manifestsHandler) Description() string {
	return "Render plain kustomize manifests"
}

func (h *manifestsHandler) PromptInteractive(opts *Options) error {
	return nil
}

func (h *manifestsHandler) Scaffold(s *Scaffolder, baseDir string, opts Options) (map[string]string, error) {
	files := make(map[string]string)

	contentK, err := s.render("templates/raw/kustomization.yaml.tpl", opts)
	if err != nil {
		return nil, err
	}
	files[filepath.Join(baseDir, "kustomization.yaml")] = contentK

	manifestsDir := filepath.Join(baseDir, "manifests")

	contentR, err := s.render("templates/raw/README.md.tpl", opts)
	if err != nil {
		return nil, err
	}
	files[filepath.Join(manifestsDir, "README.md")] = contentR

	contentD, err := s.render("templates/raw/deployment.yaml.tpl", opts)
	if err != nil {
		return nil, err
	}
	files[filepath.Join(manifestsDir, "deployment.yaml")] = contentD

	return files, nil
}
