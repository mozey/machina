//go:build mage
// +build mage

// Mage tasks wrapping the existing wails3 task targets. Run "mage -l" to list them.
package main

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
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

// tapDirPath returns the local path of the homebrew-tap repo: $TAP_DIR when
// set, otherwise ../homebrew-tap relative to the repo root (a sibling project).
func tapDirPath() string {
	if v := os.Getenv("TAP_DIR"); v != "" {
		return v
	}
	return "../homebrew-tap"
}

// tapDir returns the tap repo path, erroring when it has not been cloned yet.
func tapDir() (string, error) {
	dir := tapDirPath()
	if _, err := os.Stat(dir); err != nil {
		return "", fmt.Errorf("tap repo %s does not exist; run `mage tapinit` first", dir)
	}
	return dir, nil
}

// fileSHA256 returns the hex-encoded sha256 digest of the file at path.
func fileSHA256(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

// caskTemplate is the Homebrew cask for the machina app; the verbs are the
// version and sha256. The #{version} occurrences stay as Ruby interpolation on
// purpose: Homebrew substitutes them with the cask version at install time.
const caskTemplate = `cask "machina" do
  version "%s"
  sha256 "%s"

  url "https://github.com/mozey/machina/releases/download/v#{version}/machina-#{version}-darwin-universal.zip"
  name "machina"
  desc "Cross-platform typing tutor inspired by stamina"
  homepage "https://github.com/mozey/machina"

  livecheck do
    url "https://github.com/mozey/machina/releases/latest"
    regex(/machina[._-]v?(\d+(?:\.\d+)+)[._-]darwin(?:-universal)?\.zip/i)
  end

  app "machina.app"
end
`

func caskContent(version, sha string) string {
	return fmt.Sprintf(caskTemplate, version, sha)
}

// writeCask generates Casks/machina.rb in the tap repo from the darwin zip in
// bin/, which must exist (run "mage builddarwin" first).
func writeCask(dir, version string) error {
	zipPath := filepath.Join("bin", darwinArtifactName(version))
	if _, err := os.Stat(zipPath); err != nil {
		return fmt.Errorf("%s not found; run `mage builddarwin` first", zipPath)
	}
	sha, err := fileSHA256(zipPath)
	if err != nil {
		return err
	}
	casksDir := filepath.Join(dir, "Casks")
	if err := os.MkdirAll(casksDir, 0o755); err != nil {
		return err
	}
	caskPath := filepath.Join(casksDir, "machina.rb")
	if err := os.WriteFile(caskPath, []byte(caskContent(version, sha)), 0o644); err != nil {
		return err
	}
	fmt.Println("wrote", caskPath)
	return nil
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

// TapCask generates Casks/machina.rb in the tap repo for the current version.
func TapCask() error {
	v, err := readVersion()
	if err != nil {
		return err
	}
	dir, err := tapDir()
	if err != nil {
		return err
	}
	return writeCask(dir, v)
}

// syncTap verifies the release asset is publicly reachable, writes the cask
// into the tap repo, and commits+pushes it when it changed. Draft release
// assets are not publicly reachable, so the check doubles as the "you forgot
// to publish" guard.
func syncTap(dir, version string) error {
	zipPath := filepath.Join("bin", darwinArtifactName(version))
	if _, err := os.Stat(zipPath); err != nil {
		return fmt.Errorf("%s not found; run `mage builddarwin` first", zipPath)
	}
	url := fmt.Sprintf("https://github.com/mozey/machina/releases/download/v%s/%s",
		version, darwinArtifactName(version))
	if err := runCommand("curl", "-fIL", url); err != nil {
		return fmt.Errorf("release asset not publicly reachable; publish the draft release first (gh release publish v%s)", version)
	}
	if err := writeCask(dir, version); err != nil {
		return err
	}
	if err := runCommand("git", "-C", dir, "add", "Casks/machina.rb"); err != nil {
		return err
	}
	// Stage the README too when present, so a first TapInit pushes it instead
	// of leaving it untracked in the local clone.
	if _, err := os.Stat(filepath.Join(dir, "README.md")); err == nil {
		if err := runCommand("git", "-C", dir, "add", "README.md"); err != nil {
			return err
		}
	}
	// diff --cached --quiet exits non-zero when there are staged changes.
	if err := runCommand("git", "-C", dir, "diff", "--cached", "--quiet"); err != nil {
		if err := runCommand("git", "-C", dir, "commit", "-m", "machina "+version); err != nil {
			return err
		}
		return runCommand("git", "-C", dir, "push")
	}
	fmt.Println("cask unchanged; nothing to commit")
	return nil
}

// TapRelease syncs the cask for the current version to the tap repo and pushes
// it. The GitHub release must be published first: draft assets are not
// publicly reachable, so TapRelease fails by design until then.
func TapRelease() error {
	v, err := readVersion()
	if err != nil {
		return err
	}
	dir, err := tapDir()
	if err != nil {
		return err
	}
	return syncTap(dir, v)
}

// TapInit performs one-time setup of the mozey/homebrew-tap repo: creates it
// on GitHub when absent, clones it locally when missing, seeds the README,
// then syncs the cask for the current version.
func TapInit() error {
	v, err := readVersion()
	if err != nil {
		return err
	}
	dir := tapDirPath()
	if err := runCommand("gh", "repo", "view", "mozey/homebrew-tap"); err != nil {
		if err := runCommand("gh", "repo", "create", "mozey/homebrew-tap", "--public"); err != nil {
			return err
		}
	}
	if _, err := os.Stat(dir); err != nil {
		if err := runCommand("git", "clone", "https://github.com/mozey/homebrew-tap", dir); err != nil {
			return err
		}
	}
	readmePath := filepath.Join(dir, "README.md")
	if _, err := os.Stat(readmePath); err != nil {
		// MkdirAll is a no-op when the clone already created the dir.
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return err
		}
		readme := `Homebrew tap for mozey's projects.

- **[machina](https://github.com/mozey/machina)**

  ` + "```sh" + `
  brew install --cask --no-quarantine mozey/tap/machina
  ` + "```" + `
`
		if err := os.WriteFile(readmePath, []byte(readme), 0o644); err != nil {
			return err
		}
	}
	return syncTap(dir, v)
}

// releaseNotes returns the markdown body for the GitHub release of version.
// It leads with the install routes that avoid the macOS Gatekeeper warning
// (Homebrew tap and curl; neither sets the quarantine attribute), with the
// browser-download fallback last. gh prepends this body to the generated notes.
func releaseNotes(version string) string {
	body := `## Install (macOS)

**Homebrew — no Gatekeeper warning:**

` + "```sh" + `
brew install --cask --no-quarantine mozey/tap/machina
` + "```" + `

(` + "`--no-quarantine`" + ` is needed because Homebrew quarantines cask downloads by default; without it macOS blocks the ad-hoc-signed app.)

**Direct download with curl — no Gatekeeper warning** (curl does not set the quarantine attribute):

` + "```sh" + `
curl -fLO https://github.com/mozey/machina/releases/download/v<version>/machina-<version>-darwin-universal.zip
unzip machina-<version>-darwin-universal.zip
open machina.app
` + "```" + `

**Browser download — macOS Gatekeeper will warn** ("cannot verify the developer"; "damaged and can't be opened" on Sequoia+). After unzipping, either run ` + "`xattr -dr com.apple.quarantine machina.app`" + `, or open System Settings → Privacy & Security → "Open Anyway" (right-click → Open does not work for unsigned apps on macOS Sequoia and later).

Windows and Linux artifacts are attached to this release; see the README for Linux runtime requirements.
`
	return strings.ReplaceAll(body, "<version>", version)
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
	// The notes body leads with the install instructions; gh prepends it to
	// the auto-generated notes.
	if err := os.MkdirAll("bin", 0o755); err != nil {
		return err
	}
	notesPath := filepath.Join("bin", fmt.Sprintf("release-notes-%s.md", v))
	if err := os.WriteFile(notesPath, []byte(releaseNotes(v)), 0o644); err != nil {
		return err
	}
	return runCommand("gh", "release", "create", tag,
		"--draft", "--generate-notes",
		"--title", "machina "+tag,
		"--notes-file", notesPath,
		filepath.Join("bin", darwinArtifactName(v)),
		filepath.Join("bin", windowsArtifactName(v)),
		filepath.Join("bin", linuxArtifactName(v)))
}
