package scaffold

import (
	"bytes"
	"os/exec"
)

// HelmRunner executes helm commands. It can be replaced in tests.
type HelmRunner interface {
	Run(args ...string) (stdout string, stderr string, err error)
}

type execHelmRunner struct{}

func (e *execHelmRunner) Run(args ...string) (string, string, error) {
	cmd := exec.Command("helm", args...)
	var stdout bytes.Buffer
	var stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err := cmd.Run()
	return stdout.String(), stderr.String(), err
}
