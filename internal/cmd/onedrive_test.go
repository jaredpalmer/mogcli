package cmd

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestResolveOneDrivePutLocalPathRejectsTraversal(t *testing.T) {
	t.Parallel()

	_, err := resolveOneDrivePutLocalPath("../secrets.txt")
	if err == nil {
		t.Fatal("expected traversal rejection")
	}
	if !strings.Contains(err.Error(), "path escapes base directory") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestResolveOneDrivePutLocalPathResolvesRelativePath(t *testing.T) {
	t.Parallel()

	cwd, err := os.Getwd()
	if err != nil {
		t.Fatalf("os.Getwd failed: %v", err)
	}

	got, err := resolveOneDrivePutLocalPath("./fixtures/report.txt")
	if err != nil {
		t.Fatalf("resolveOneDrivePutLocalPath failed: %v", err)
	}

	want := filepath.Join(cwd, "fixtures", "report.txt")
	if got != want {
		t.Fatalf("unexpected resolved path: got %q want %q", got, want)
	}
}

func TestResolveOneDriveOutPathDefaultsToDownloadsDir(t *testing.T) {
	setTempUserConfigEnv(t)

	got, err := resolveOneDriveOutPath("/Reports/report.pdf", "")
	if err != nil {
		t.Fatalf("resolveOneDriveOutPath failed: %v", err)
	}

	if !strings.HasSuffix(got, filepath.Join("mogcli", "onedrive-downloads", "report.pdf")) {
		t.Fatalf("expected download path under mogcli downloads dir, got %q", got)
	}
}

func TestResolveOneDriveOutPathRejectsTraversal(t *testing.T) {
	t.Parallel()

	_, err := resolveOneDriveOutPath("/Reports/report.pdf", "../outside.txt")
	if err == nil {
		t.Fatal("expected traversal rejection")
	}
	if !strings.Contains(err.Error(), "path escapes base directory") {
		t.Fatalf("unexpected error: %v", err)
	}
}
