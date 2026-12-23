// Package docker contains linting related mage targets.
package docker

import (
	"github.com/beatlabs/bake/internal/sh"

	"github.com/magefile/mage/mg"
)

// DockerFiles to lint.
var DockerFiles = []string{"./infra/deploy/local/Dockerfile"}

// Args are the cli args passsed to Hadolint.
var Args = []string{
	ignoreFlag, "DL3008", // Pin versions in apt get install
	ignoreFlag, "DL4001", // Either use Wget or Curl but not both
	ignoreFlag, "DL4006", // Set the SHELL option -o pipefail
	ignoreFlag, "DL3059", // Multiple consecutive `RUN` instructions. Consider consolidation.
}

const (
	cmd        = "hadolint"
	ignoreFlag = "--ignore"
	namespace  = "lint"
)

// Lint groups together lint related tasks.
type Lint mg.Namespace

// Docker lints the docker file.
func (l Lint) Docker() error {
	sh.PrintStartTarget(namespace, "docker")
	for _, path := range DockerFiles {
		args := append(Args, path) // nolint:gocritic
		if err := sh.RunV(cmd, args...); err != nil {
			return err
		}
	}
	return nil
}
