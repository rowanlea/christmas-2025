package main

import (
	"runtime/debug"
	"strings"
	"testing"
)

func TestVersionLineNamesTagCommitDateAndPlatform(t *testing.T) {
	info := &debug.BuildInfo{
		GoVersion: "go1.25.14",
		Settings: []debug.BuildSetting{
			{Key: "GOOS", Value: "linux"},
			{Key: "GOARCH", Value: "arm64"},
			{Key: "vcs.revision", Value: "3218b26a1c4e5f60718293a4b5c6d7e8f9012345"},
			{Key: "vcs.time", Value: "2026-12-02T10:15:00Z"},
			{Key: "vcs.modified", Value: "false"},
		},
	}
	got := versionLine("v0.1.1", info)
	want := "hth v0.1.1 (commit 3218b26a1c4e, 2026-12-02T10:15:00Z, go1.25.14, linux/arm64)"
	if got != want {
		t.Fatalf("got  %q\nwant %q", got, want)
	}
}

func TestVersionLineMarksUncommittedChanges(t *testing.T) {
	info := &debug.BuildInfo{Settings: []debug.BuildSetting{
		{Key: "vcs.revision", Value: "3218b26a1c4e5f60718293a4b5c6d7e8f9012345"},
		{Key: "vcs.modified", Value: "true"},
	}}
	if got := versionLine("dev", info); !strings.Contains(got, "commit 3218b26a1c4e+dirty") {
		t.Fatalf("got %q", got)
	}
}

func TestVersionLineWithoutBuildInfo(t *testing.T) {
	if got := versionLine("dev", nil); got != "hth dev" {
		t.Fatalf("got %q", got)
	}
}
