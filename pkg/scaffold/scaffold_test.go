package scaffold

import (
	"fmt"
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
		Type:      "manifests",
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

func TestScaffoldHelm(t *testing.T) {
	fs := afero.NewMemMapFs()
	s := New(fs)
	s.SetHelmRunner(&fakeHelmRunner{
		valuesOutput:   "replicaCount: 1\n",
		templateOutput: "apiVersion: v1\nkind: ConfigMap\n",
	})

	opts := Options{
		Name:          "helm-app",
		Root:          "root",
		Type:          "helm",
		ChartRepoName: "bitnami",
		ChartRepoURL:  "https://charts.example.com",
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

func TestScaffoldHelmOCI(t *testing.T) {
	fs := afero.NewMemMapFs()
	s := New(fs)
	s.SetHelmRunner(&fakeHelmRunner{
		valuesOutput:   "controller: nginx\n",
		templateOutput: "apiVersion: v1\nkind: Service\n",
	})

	opts := Options{
		Name:         "oci-app",
		Root:         "root",
		Type:         "helm-oci",
		ChartName:    "oci://example/nginx",
		ChartVersion: "1.0.0",
		Labels: []config.LabelDefinition{
			{Name: "service", Key: "custom.org/service"},
		},
		LabelValues: map[string]string{
			"service": "oci-svc",
		},
	}

	if err := s.Scaffold(opts); err != nil {
		t.Fatalf("Scaffold failed: %v", err)
	}

	assertExists(t, fs, "root/oci-app/base/helmfile.yaml")
	assertExists(t, fs, "root/oci-app/base/values.yaml")

	content, _ := afero.ReadFile(fs, "root/oci-app/base/helmfile.yaml")
	if !strings.Contains(string(content), "chart: oci://example/nginx") {
		t.Errorf("helmfile missing oci chart ref")
	}

	valuesContent, _ := afero.ReadFile(fs, "root/oci-app/base/values.yaml")
	if !strings.Contains(string(valuesContent), "controller: nginx") {
		t.Errorf("values.yaml missing fetched content")
	}
}

type fakeHelmRunner struct {
	valuesOutput   string
	templateOutput string
}

func (f *fakeHelmRunner) Run(args ...string) (string, string, error) {
	if len(args) == 0 {
		return "", "", fmt.Errorf("no helm arguments provided")
	}

	switch args[0] {
	case "show":
		return f.valuesOutput, "", nil
	case "template":
		return f.templateOutput, "", nil
	default:
		return "", "", fmt.Errorf("unexpected helm command: %s", args[0])
	}
}

func assertExists(t *testing.T, fs afero.Fs, path string) {
	if exists, _ := afero.Exists(fs, path); !exists {
		t.Errorf("expected file %s to exist", path)
	}
}
