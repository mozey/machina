//go:build mage
// +build mage

// Mage tasks wrapping the existing wails3 task targets. Run "mage -l" to list them.
package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// runCommand is the hook every target uses to run external commands. Tests
// replace it with a fake that records invocations instead of executing them.
var runCommand = execRunner

func execRunner(name string, args ...string) error {
	cmd := exec.Command(name, args...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

// readVersion returns the trimmed contents of the repo VERSION file.
func readVersion() (string, error) {
	b, err := os.ReadFile("VERSION")
	if err != nil {
		return "", fmt.Errorf("read VERSION: %w", err)
	}
	v := strings.TrimSpace(string(b))
	if v == "" {
		return "", fmt.Errorf("VERSION is empty")
	}
	return v, nil
}

func darwinArtifactName(version string) string {
	return fmt.Sprintf("machina-%s-darwin-universal.zip", version)
}

func windowsArtifactName(version string) string {
	return fmt.Sprintf("machina-%s-windows-amd64.exe", version)
}

func linuxArtifactName(version string) string {
	return fmt.Sprintf("machina-%s-linux-amd64", version)
}

// Version prints the version from the VERSION file.
func Version() error {
	v, err := readVersion()
	if err != nil {
		return err
	}
	fmt.Println(v)
	return nil
}

// BuildDarwin builds and packages the macOS universal .app, then zips it
// (ditto keeps machina.app as the top-level entry and preserves resource forks).
func BuildDarwin() error {
	v, err := readVersion()
	if err != nil {
		return err
	}
	if err := runCommand("wails3", "task", "darwin:package:universal"); err != nil {
		return err
	}
	return runCommand("ditto", "-c", "-k", "--sequesterRsrc", "--keepParent",
		"bin/machina.app", filepath.Join("bin", darwinArtifactName(v)))
}

// BuildWindows cross-compiles the Windows executable (CGO-free, no Docker
// needed), then copies it to its versioned name.
func BuildWindows() error {
	v, err := readVersion()
	if err != nil {
		return err
	}
	// ARCH=amd64: the Taskfile defaults to the host arch (arm64 on this
	// machine), but the release artifact is named windows-amd64.
	if err := runCommand("wails3", "task", "windows:build", "ARCH=amd64"); err != nil {
		return err
	}
	return runCommand("cp", "bin/machina.exe", filepath.Join("bin", windowsArtifactName(v)))
}

// BuildLinux cross-compiles the Linux amd64 binary via Docker (Linux needs
// CGO for the GTK/WebKit webview, so a native Linux toolchain is required -
// the wails-cross-amd64 image provides it), then copies it to its versioned
// name.
func BuildLinux() error {
	v, err := readVersion()
	if err != nil {
		return err
	}
	// ARCH=amd64: the release artifact is named linux-amd64; the explicit arch
	// keeps the name truthful regardless of the host architecture.
	// CROSS_IMAGE=wails-cross-amd64: the stock wails-cross image is built for
	// the host arch (arm64 on this machine), whose native gcc cannot emit
	// amd64 code; the amd64 image variant must be built once with
	// "docker build --platform linux/amd64 --load -t wails-cross-amd64
	// -f build/docker/Dockerfile.cross build/docker/" (see README).
	if err := runCommand("wails3", "task", "linux:build", "ARCH=amd64",
		"CROSS_IMAGE=wails-cross-amd64"); err != nil {
		return err
	}
	return runCommand("cp", "bin/machina", filepath.Join("bin", linuxArtifactName(v)))
}

// BuildAll builds every release artifact (darwin, then windows, then linux).
func BuildAll() error {
	if err := BuildDarwin(); err != nil {
		return err
	}
	if err := BuildWindows(); err != nil {
		return err
	}
	return BuildLinux()
}

// Release tags the version (unless the tag already exists), builds all
// artifacts, and creates a draft GitHub release with them attached.
func Release() error {
	v, err := readVersion()
	if err != nil {
		return err
	}
	tag := "v" + v
	// rev-parse exits non-zero when the tag does not exist yet.
	if err := runCommand("git", "rev-parse", "-q", "--verify", "refs/tags/"+tag); err != nil {
		if err := runCommand("git", "tag", tag); err != nil {
			return err
		}
	}
	// gh release create refuses to run until the tag is on the remote;
	// pushing an already-pushed tag is a no-op.
	if err := runCommand("git", "push", "origin", tag); err != nil {
		return err
	}
	if err := BuildAll(); err != nil {
		return err
	}
	// gh prints the release URL on stdout, which execRunner streams through.
	return runCommand("gh", "release", "create", tag,
		"--draft", "--generate-notes",
		"--title", "machina "+tag,
		filepath.Join("bin", darwinArtifactName(v)),
		filepath.Join("bin", windowsArtifactName(v)),
		filepath.Join("bin", linuxArtifactName(v)))
}
