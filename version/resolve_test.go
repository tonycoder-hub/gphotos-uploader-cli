package version

import (
	"runtime/debug"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestResolveVersion(t *testing.T) {
	const modulePath = "github.com/gphotosuploader/gphotos-uploader-cli"

	tests := []struct {
		name     string
		injected string
		info     *debug.BuildInfo
		want     string
	}{
		{
			// The toolchain records "v6.0.1". Release ldflags use GoReleaser's
			// {{ .Version }}, which drops that leading "v" (the v6.0.0 binary
			// prints "gphotos-uploader-cli Version: 6.0.0"), so the resolved
			// version is the tag without the prefix.
			name: "empty ldflags uses module version",
			info: buildInfo(modulePath, "v6.0.1"),
			want: "6.0.1",
		},
		{
			// A "/v6" module path does not move the major version out of
			// Main.Version. Only the leading "v" is removed.
			name: "major suffix in the module path is not part of the version",
			info: buildInfo(modulePath+"/v6", "v6.0.1"),
			want: "6.0.1",
		},
		{
			name: "pseudo-version keeps the commit and dirty suffix",
			info: buildInfo(modulePath, "v0.0.0-20261124074843-3612ba58293b+dirty"),
			want: "0.0.0-20261124074843-3612ba58293b+dirty",
		},
		{
			name: "devel falls back",
			info: buildInfo(modulePath, "(devel)"),
			want: defaultVersionString,
		},
		{
			name: "empty module version falls back",
			info: buildInfo(modulePath, ""),
			want: defaultVersionString,
		},
		{
			name: "missing build info falls back",
			info: nil,
			want: defaultVersionString,
		},
		{
			name:     "ldflags win over module version",
			injected: "6.0.0",
			info:     buildInfo(modulePath, "v6.0.1"),
			want:     "6.0.0",
		},
		{
			name:     "ldflags win over devel",
			injected: "1.2.3",
			info:     buildInfo(modulePath, "(devel)"),
			want:     "1.2.3",
		},
		{
			// Linker-injected values are returned unchanged, including a leading "v".
			name:     "ldflags are not reformatted",
			injected: "v6.0.0",
			info:     buildInfo(modulePath+"/v6", "v6.0.1"),
			want:     "v6.0.0",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := resolveVersion(tt.injected, tt.info)
			require.Equal(t, tt.want, got)
		})
	}
}

func TestResolveVersionPrintsLikeReleaseBuilds(t *testing.T) {
	got := resolveVersion("", buildInfo("github.com/gphotosuploader/gphotos-uploader-cli", "v6.0.1"))
	info := &Info{Application: "gphotos-uploader-cli", VersionString: got}
	require.Equal(t, "gphotos-uploader-cli Version: 6.0.1", info.String())
}

func buildInfo(path, modVersion string) *debug.BuildInfo {
	return &debug.BuildInfo{
		Main: debug.Module{
			Path:    path,
			Version: modVersion,
		},
	}
}
