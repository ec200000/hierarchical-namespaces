//go:build tools
// +build tools

//
// This is used to ensure that various tools are included in the /vendor directory.  See
// https://stackoverflow.com/questions/52428230/how-do-go-modules-work-with-installable-commands.
package hack

import (
	_ "honnef.co/go/tools/cmd/staticcheck"
	_ "sigs.k8s.io/controller-tools/cmd/controller-gen"
)

// setup-envtest is intentionally not listed here: recent versions (which download envtest binaries
// from the controller-tools GitHub releases, since the old GCS bucket is gone) require newer
// k8s.io/* libraries than HNC uses. It's installed standalone by `make build-setup-envtest`.
