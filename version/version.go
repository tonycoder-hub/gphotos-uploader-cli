package version

import (
	"fmt"
	"runtime/debug"
)

// VersionInfo contains all info injected during build
var VersionInfo *Info

// Base version information.
// We use semantic version (see https://semver.org/ for more information).
var (
	// versionString is set with -ldflags "-X ...versionString=...".
	// Release builds set it from GoReleaser's {{ .Version }}, which is the
	// git tag without a leading "v" (tag v6.0.0 is injected as "6.0.0").
	// `make build` sets it from `git describe --tags --always --dirty`.
	// Empty means the linker did not inject a version.
	versionString = "" // git tag, output of $(git describe --tags --always --dirty)

	// defaultVersionString is used when ldflags did not set a version and
	// build info has none either: the version is missing, or it is "(devel)"
	// (`go build -buildvcs=false`, `go run`).
	defaultVersionString = "0.0.0-git"
)

type Info struct {
	Application   string `json:"Application"`
	VersionString string `json:"VersionString"`
}

func NewInfo() *Info {
	return &Info{
		Application:   "gphotos-uploader-cli",
		VersionString: versionString,
	}
}

func (i *Info) String() string {
	return fmt.Sprintf("%s Version: %s", i.Application, i.VersionString)
}

func init() {
	info, _ := debug.ReadBuildInfo()
	versionString = resolveVersion(versionString, info)
	VersionInfo = NewInfo()
}

// resolveVersion chooses the version string to report.
//
// injected is the ldflags value. It wins when set, and is returned unchanged.
// Otherwise the module version from info is used. The Go toolchain records
// that version with a leading "v" (for example "v6.0.1"), including when the
// module path ends in "/v6". Release builds omit that prefix, so it is
// removed when a digit follows it. An empty version or "(devel)" falls back
// to defaultVersionString.
func resolveVersion(injected string, info *debug.BuildInfo) string {
	if injected != "" {
		return injected
	}
	if v := moduleVersion(info); v != "" {
		return v
	}
	return defaultVersionString
}

func moduleVersion(info *debug.BuildInfo) string {
	if info == nil {
		return ""
	}
	v := info.Main.Version
	if v == "" || v == "(devel)" {
		return ""
	}
	return trimModuleVersionPrefix(v)
}

// trimModuleVersionPrefix drops the leading "v" the toolchain adds to module
// versions. The major version stays, so "v6.0.1" becomes "6.0.1" whether or
// not the module path itself ends in "/v6".
func trimModuleVersionPrefix(v string) string {
	if len(v) >= 2 && v[0] == 'v' && v[1] >= '0' && v[1] <= '9' {
		return v[1:]
	}
	return v
}
