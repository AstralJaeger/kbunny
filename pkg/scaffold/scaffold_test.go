package scaffold

import (
	"strings"
	"testing"

	"github.com/spf13/afero"
)

func TestScaffoldKustomize(t *testing.T) {
	fs := afero.NewMemMapFs()
	s := New(fs)

	opts := Options{
		Name:      "test-app",
		Root:      "root",
		Type:      "kustomize",
		Owner:     "valid-owner",
		Team:      "valid-team",
		Service:   "test-svc",
		Tier:      "1",
		Overlays:  []string{"dev", "prod"},
		Namespace: "test-ns",
		LabelKeys: map[string]string{
			"owner":   "custom.org/owner",
			"team":    "custom.org/team",
			"service": "custom.org/service",
			"tier":    "custom.org/tier",
		},
	}

	if err := s.Scaffold(opts); err != nil {
		t.Fatalf("Scaffold failed: %v", err)
	}

	// Verify file existence
	assertExists(t, fs, "root/test-app/base/kustomization.yaml")
	assertExists(t, fs, "root/test-app/components/namespace/namespace.yaml")
	assertExists(t, fs, "root/test-app/overlays/dev/kustomization.yaml")
	assertExists(t, fs, "root/test-app/README.md")

	// Verify content
	content, _ := afero.ReadFile(fs, "root/test-app/base/kustomization.yaml")
	strContent := string(content)
	if !strings.Contains(strContent, "custom.org/owner: valid-owner") {
		t.Errorf("kustomization.yaml missing owner label. Got:\n%s", strContent)
	}
}

func TestScaffoldHelmfile(t *testing.T) {
	fs := afero.NewMemMapFs()
	s := New(fs)

	opts := Options{
		Name:          "helm-app",
		Root:          "root",
		Type:          "helmfile",
		Owner:         "check",
		Team:          "team",
		Service:       "svc",
		Tier:          "2",
		ChartRepoName: "bitnami",
		ChartName:     "nginx",
		ChartVersion:  "1.0.0",
		LabelKeys: map[string]string{
			"owner":   "custom.org/owner",
			"team":    "custom.org/team",
			"service": "custom.org/service",
			"tier":    "custom.org/tier",
		},
	}

	if err := s.Scaffold(opts); err != nil {
		t.Fatalf("Scaffold failed: %v", err)
	}

	assertExists(t, fs, "root/helm-app/base/helmfile.yaml")
	assertExists(t, fs, "root/helm-app/base/values.yaml")

	content, _ := afero.ReadFile(fs, "root/helm-app/base/helmfile.yaml")
	if !strings.Contains(string(content), "chart: bitnami/nginx") {
		t.Errorf("helmfile missing chart ref")
	}
}

func assertExists(t *testing.T, fs afero.Fs, path string) {
	if exists, _ := afero.Exists(fs, path); !exists {
		t.Errorf("expected file %s to exist", path)
	}
}
