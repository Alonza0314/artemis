// Package version is the build's version info, injected at build time with
// -ldflags (see the Makefile and docker/Dockerfile):
//
//	-X backend/version.Version=$(git describe --tags --always --dirty)
//	-X backend/version.Commit=$(git rev-parse --short HEAD)
//	-X backend/version.BuildTime=$(date -u +%Y-%m-%dT%H:%M:%SZ)
//
// Each is "dev" when unknown (a plain `go build` or `go test`).
package version

import "time"

var (
	Version   = "dev"
	Commit    = "dev"
	BuildTime = "dev"
)

// StartedAt is when this process started (the package is initialised at
// start-up).
var StartedAt = time.Now().UTC()
