package scaffold

import (
	"strings"
	"testing"

	"kbunny/pkg/config"

	"github.com/spf13/afero"
)

func TestScaffoldKustomize(t *testing.T) {
	fs := afero.NewMemMapFs()
	s := New(fs)

	opts := Options{
		Name:      "test-app",
		Root:      "root",
		Type:      "raw",
		Overlays:  []string{"dev", "prod"},
		Namespace: "test-ns",
		Labels: []config.LabelDefinition{
			{Name: "owner", Key: "custom.org/owner"},
			{Name: "team", Key: "custom.org/team"},
			{Name: "service", Key: "custom.org/service"},
			{Name: "tier", Key: "custom.org/tier"},
		},
		LabelValues: map[string]string{
			"owner":   "valid-owner",
			"team":    "valid-team",
			"service": "test-svc",
			"tier":    "1",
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
	// Expect quotes now
	if !strings.Contains(strContent, "custom.org/owner: \"valid-owner\"") {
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
		ChartRepoName: "bitnami",
		ChartName:     "nginx",
		ChartVersion:  "1.0.0",
		Labels: []config.LabelDefinition{
			{Name: "owner", Key: "custom.org/owner"},
			{Name: "team", Key: "custom.org/team"},
			{Name: "service", Key: "custom.org/service"},
			{Name: "tier", Key: "custom.org/tier"},
		},
		LabelValues: map[string]string{
			"owner":   "check",
			"team":    "team",
			"service": "svc",
			"tier":    "2",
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
