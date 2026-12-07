// Package version holds build metadata for the fops binary.
//
// Release builds inject the values at link time, for example:
//
//	go build -ldflags "-X github.com/JacksonAll/fops/internal/version.Version=1.0.0"
//
// Builds without ldflags (such as `go install`) fall back to the module
// version and VCS information that the Go toolchain embeds automatically.
package version

import (
	"fmt"
	"runtime"
	"runtime/debug"
)

// These variables are overridden with -ldflags "-X ..." by the Makefile and
// GoReleaser. They are variables, not constants, because -X can only set
// package-level string variables.
var (
	Version = "dev"
	Commit  = "none"
	Date    = "unknown"
)

// Info is a snapshot of the build metadata.
type Info struct {
	Version   string
	Commit    string
	Date      string
	GoVersion string
	Platform  string
}

// Get returns the build metadata, filling gaps from the embedded build info
// when the binary was not built with ldflags.
func Get() Info {
	info := Info{
		Version:   Version,
		Commit:    Commit,
		Date:      Date,
		GoVersion: runtime.Version(),
		Platform:  runtime.GOOS + "/" + runtime.GOARCH,
	}
	if bi, ok := debug.ReadBuildInfo(); ok {
		fillFromBuildInfo(&info, bi)
	}
	return info
}

func fillFromBuildInfo(info *Info, bi *debug.BuildInfo) {
	if info.Version == "dev" && bi.Main.Version != "" && bi.Main.Version != "(devel)" {
		info.Version = bi.Main.Version
	}
	for _, s := range bi.Settings {
		switch {
		case s.Key == "vcs.revision" && info.Commit == "none":
			info.Commit = s.Value
		case s.Key == "vcs.time" && info.Date == "unknown":
			info.Date = s.Value
		}
	}
}

// String renders the metadata on one line, as printed by `fops --version`.
func (i Info) String() string {
	return fmt.Sprintf("%s (commit %s, built %s, %s, %s)",
		i.Version, i.Commit, i.Date, i.GoVersion, i.Platform)
}
