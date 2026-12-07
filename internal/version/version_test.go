package version

import (
	"runtime/debug"
	"strings"
	"testing"
)

func TestFillFromBuildInfo(t *testing.T) {
	bi := &debug.BuildInfo{
		Main: debug.Module{Version: "v1.2.3"},
		Settings: []debug.BuildSetting{
			{Key: "vcs.revision", Value: "abc123"},
			{Key: "vcs.time", Value: "2026-01-02T03:04:05Z"},
		},
	}

	tests := []struct {
		name string
		in   Info
		want Info
	}{
		{
			name: "defaults are filled from build info",
			in:   Info{Version: "dev", Commit: "none", Date: "unknown"},
			want: Info{Version: "v1.2.3", Commit: "abc123", Date: "2026-01-02T03:04:05Z"},
		},
		{
			name: "ldflags values win over build info",
			in:   Info{Version: "1.0.0", Commit: "deadbee", Date: "2026-12-01T00:00:00Z"},
			want: Info{Version: "1.0.0", Commit: "deadbee", Date: "2026-12-01T00:00:00Z"},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := tc.in
			fillFromBuildInfo(&got, bi)
			if got != tc.want {
				t.Errorf("got %+v, want %+v", got, tc.want)
			}
		})
	}
}

func TestFillFromBuildInfoIgnoresDevelVersion(t *testing.T) {
	info := Info{Version: "dev", Commit: "none", Date: "unknown"}
	fillFromBuildInfo(&info, &debug.BuildInfo{Main: debug.Module{Version: "(devel)"}})
	if info.Version != "dev" {
		t.Errorf("Version = %q, want %q", info.Version, "dev")
	}
}

func TestString(t *testing.T) {
	s := Info{Version: "1.0.0", Commit: "abc", Date: "d", GoVersion: "go1.27.4", Platform: "linux/amd64"}.String()
	for _, want := range []string{"1.0.0", "commit abc", "built d", "go1.27.4", "linux/amd64"} {
		if !strings.Contains(s, want) {
			t.Errorf("String() = %q, missing %q", s, want)
		}
	}
}
