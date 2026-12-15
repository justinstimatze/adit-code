// Package version reports the adit-code version.
package version

import "runtime/debug"

// Version is the adit-code version string. Release builds set it with
// -ldflags "-X github.com/justinstimatze/adit-code/internal/version.Version=<tag>".
// Otherwise it comes from the module version that `go install ...@vX.Y.Z`
// records in the binary, and stays "dev" for a local build.
var Version = "dev"

func init() {
	if Version != "dev" {
		return
	}
	if info, ok := debug.ReadBuildInfo(); ok && info.Main.Version != "" && info.Main.Version != "(devel)" {
		Version = info.Main.Version
	}
}
