//go:build mage

package main

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// runCommand is declared in Magefile.go with the exec-based default; tests
// swap it via withRunner below.

// fakeRunner records every invocation and can simulate the git tag check.
// failOn holds command prefixes that should fail (non-zero exit), e.g. the
// curl reachability check or git diff --cached --quiet reporting changes.
type fakeRunner struct {
	calls            []string
	revParseSucceeds bool
	failOn           []string
}

func (f *fakeRunner) run(name string, args ...string) error {
	call := name + " " + strings.Join(args, " ")
	f.calls = append(f.calls, call)
	if name == "git" && len(args) > 0 && args[0] == "rev-parse" && !f.revParseSucceeds {
		return fmt.Errorf("exit status 1 (tag absent)")
	}
	for _, prefix := range f.failOn {
		if strings.HasPrefix(call, prefix) {
			return fmt.Errorf("exit status 1 (simulated failure: %s)", prefix)
		}
	}
	return nil
}

func assertCalls(t *testing.T, got, want []string) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("got %d calls, want %d:\n%s", len(got), len(want), strings.Join(got, "\n"))
	}
	for i, w := range want {
		if got[i] != w {
			t.Errorf("call %d = %q, want %q", i, got[i], w)
		}
	}
}

func withRunner(t *testing.T, f *fakeRunner) {
	t.Helper()
	prev := runCommand
	runCommand = f.run
	t.Cleanup(func() { runCommand = prev })
}

func TestReadVersion(t *testing.T) {
	v, err := readVersion()
	if err != nil {
		t.Fatalf("readVersion() error: %v", err)
	}
	if v != "0.1.0" {
		t.Fatalf("readVersion() = %q, want %q", v, "0.1.0")
	}
}

func TestReadVersionMissing(t *testing.T) {
	t.Chdir(t.TempDir())
	if _, err := readVersion(); err == nil {
		t.Fatal("readVersion() with no VERSION file should return an error")
	}
}

func TestArtifactNames(t *testing.T) {
	if got := darwinArtifactName("0.1.0"); got != "machina-0.1.0-darwin-universal.zip" {
		t.Fatalf("darwinArtifactName = %q, want %q", got, "machina-0.1.0-darwin-universal.zip")
	}
	if got := windowsArtifactName("0.1.0"); got != "machina-0.1.0-windows-amd64.exe" {
		t.Fatalf("windowsArtifactName = %q, want %q", got, "machina-0.1.0-windows-amd64.exe")
	}
	if got := linuxArtifactName("0.1.0"); got != "machina-0.1.0-linux-amd64" {
		t.Fatalf("linuxArtifactName = %q, want %q", got, "machina-0.1.0-linux-amd64")
	}
}

func TestBuildDarwinCommands(t *testing.T) {
	f := &fakeRunner{}
	withRunner(t, f)
	if err := BuildDarwin(); err != nil {
		t.Fatalf("BuildDarwin() error: %v", err)
	}
	want := []string{
		"wails3 task darwin:package:universal",
		"ditto -c -k --sequesterRsrc --keepParent bin/machina.app bin/machina-0.1.0-darwin-universal.zip",
	}
	if len(f.calls) != len(want) {
		t.Fatalf("got %d calls, want %d:\n%s", len(f.calls), len(want), strings.Join(f.calls, "\n"))
	}
	for i, w := range want {
		if f.calls[i] != w {
			t.Errorf("call %d = %q, want %q", i, f.calls[i], w)
		}
	}
}

func TestBuildWindowsCommands(t *testing.T) {
	f := &fakeRunner{}
	withRunner(t, f)
	if err := BuildWindows(); err != nil {
		t.Fatalf("BuildWindows() error: %v", err)
	}
	want := []string{
		"wails3 task windows:build ARCH=amd64",
		"cp bin/machina.exe bin/machina-0.1.0-windows-amd64.exe",
	}
	if len(f.calls) != len(want) {
		t.Fatalf("got %d calls, want %d:\n%s", len(f.calls), len(want), strings.Join(f.calls, "\n"))
	}
	for i, w := range want {
		if f.calls[i] != w {
			t.Errorf("call %d = %q, want %q", i, f.calls[i], w)
		}
	}
}

func TestBuildLinuxCommands(t *testing.T) {
	f := &fakeRunner{}
	withRunner(t, f)
	if err := BuildLinux(); err != nil {
		t.Fatalf("BuildLinux() error: %v", err)
	}
	want := []string{
		"wails3 task linux:build ARCH=amd64 CROSS_IMAGE=wails-cross-amd64",
		"cp bin/machina bin/machina-0.1.0-linux-amd64",
	}
	if len(f.calls) != len(want) {
		t.Fatalf("got %d calls, want %d:\n%s", len(f.calls), len(want), strings.Join(f.calls, "\n"))
	}
	for i, w := range want {
		if f.calls[i] != w {
			t.Errorf("call %d = %q, want %q", i, f.calls[i], w)
		}
	}
}

func TestBuildAllCommands(t *testing.T) {
	f := &fakeRunner{}
	withRunner(t, f)
	if err := BuildAll(); err != nil {
		t.Fatalf("BuildAll() error: %v", err)
	}
	want := []string{
		"wails3 task darwin:package:universal",
		"ditto -c -k --sequesterRsrc --keepParent bin/machina.app bin/machina-0.1.0-darwin-universal.zip",
		"wails3 task windows:build ARCH=amd64",
		"cp bin/machina.exe bin/machina-0.1.0-windows-amd64.exe",
		"wails3 task linux:build ARCH=amd64 CROSS_IMAGE=wails-cross-amd64",
		"cp bin/machina bin/machina-0.1.0-linux-amd64",
	}
	if len(f.calls) != len(want) {
		t.Fatalf("got %d calls, want %d:\n%s", len(f.calls), len(want), strings.Join(f.calls, "\n"))
	}
	for i, w := range want {
		if f.calls[i] != w {
			t.Errorf("call %d = %q, want %q", i, f.calls[i], w)
		}
	}
}

func TestReleaseCommands(t *testing.T) {
	// Release() writes bin/release-notes-<version>.md next to the artifacts;
	// run in a temp dir with a copy of VERSION so the real bin/ is untouched.
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "VERSION"), []byte("0.1.0\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Chdir(dir)

	t.Run("tag absent creates tag then release", func(t *testing.T) {
		f := &fakeRunner{revParseSucceeds: false}
		withRunner(t, f)
		if err := Release(); err != nil {
			t.Fatalf("Release() error: %v", err)
		}
		want := []string{
			"git rev-parse -q --verify refs/tags/v0.1.0",
			"git tag v0.1.0",
			"git push origin v0.1.0",
			"wails3 task darwin:package:universal",
			"ditto -c -k --sequesterRsrc --keepParent bin/machina.app bin/machina-0.1.0-darwin-universal.zip",
			"wails3 task windows:build ARCH=amd64",
			"cp bin/machina.exe bin/machina-0.1.0-windows-amd64.exe",
			"wails3 task linux:build ARCH=amd64 CROSS_IMAGE=wails-cross-amd64",
			"cp bin/machina bin/machina-0.1.0-linux-amd64",
			"gh release create v0.1.0 --draft --generate-notes --title machina v0.1.0 --notes-file bin/release-notes-0.1.0.md bin/machina-0.1.0-darwin-universal.zip bin/machina-0.1.0-windows-amd64.exe bin/machina-0.1.0-linux-amd64",
		}
		if len(f.calls) != len(want) {
			t.Fatalf("got %d calls, want %d:\n%s", len(f.calls), len(want), strings.Join(f.calls, "\n"))
		}
		for i, w := range want {
			if f.calls[i] != w {
				t.Errorf("call %d = %q, want %q", i, f.calls[i], w)
			}
		}
	})

	t.Run("tag present skips git tag", func(t *testing.T) {
		f := &fakeRunner{revParseSucceeds: true}
		withRunner(t, f)
		if err := Release(); err != nil {
			t.Fatalf("Release() error: %v", err)
		}
		foundPush := false
		for _, c := range f.calls {
			if strings.HasPrefix(c, "git tag") {
				t.Fatalf("git tag recorded although the tag exists:\n%s", strings.Join(f.calls, "\n"))
			}
			if c == "git push origin v0.1.0" {
				foundPush = true
			}
		}
		if !foundPush {
			t.Fatalf("expected git push origin v0.1.0, got:\n%s", strings.Join(f.calls, "\n"))
		}
	})
}

// --- Homebrew tap distribution (spec/2026-12-17-homebrew-tap-distribution.md) ---

func TestCaskContent(t *testing.T) {
	want := `cask "machina" do
  version "0.1.0"
  sha256 "deadbeef"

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
	if got := caskContent("0.1.0", "deadbeef"); got != want {
		t.Fatalf("caskContent mismatch:\n got: %q\nwant: %q", got, want)
	}
}

func TestReleaseNotes(t *testing.T) {
	notes := releaseNotes("0.1.0")
	for _, want := range []string{
		"brew install --cask --no-quarantine mozey/tap/machina",
		"https://github.com/mozey/machina/releases/download/v0.1.0/machina-0.1.0-darwin-universal.zip",
		"xattr -dr com.apple.quarantine machina.app",
		"Open Anyway",
	} {
		if !strings.Contains(notes, want) {
			t.Errorf("releaseNotes missing %q", want)
		}
	}
}

func TestFileSHA256(t *testing.T) {
	path := filepath.Join(t.TempDir(), "artifact.zip")
	if err := os.WriteFile(path, []byte("hello world"), 0o644); err != nil {
		t.Fatal(err)
	}
	// Known sha256 of "hello world".
	want := "b94d27b9934d3e08a52e52d7da7dabfac484efe37a5380ee9088f7ace2efcde9"
	got, err := fileSHA256(path)
	if err != nil {
		t.Fatalf("fileSHA256() error: %v", err)
	}
	if got != want {
		t.Fatalf("fileSHA256() = %q, want %q", got, want)
	}
}

func TestTapDir(t *testing.T) {
	t.Run("defaults to ../homebrew-tap", func(t *testing.T) {
		t.Setenv("TAP_DIR", "")
		if got := tapDirPath(); got != "../homebrew-tap" {
			t.Fatalf("tapDirPath() = %q, want %q", got, "../homebrew-tap")
		}
	})

	t.Run("TAP_DIR overrides the default", func(t *testing.T) {
		dir := t.TempDir()
		t.Setenv("TAP_DIR", dir)
		if got := tapDirPath(); got != dir {
			t.Fatalf("tapDirPath() = %q, want %q", got, dir)
		}
	})

	t.Run("errors when the tap repo is missing", func(t *testing.T) {
		t.Setenv("TAP_DIR", filepath.Join(t.TempDir(), "absent-tap"))
		_, err := tapDir()
		if err == nil {
			t.Fatal("tapDir() with a missing dir should return an error")
		}
		if !strings.Contains(err.Error(), "tapinit") {
			t.Fatalf("error should mention `mage tapinit`, got: %v", err)
		}
	})

	t.Run("returns the path when the dir exists", func(t *testing.T) {
		dir := t.TempDir()
		t.Setenv("TAP_DIR", dir)
		got, err := tapDir()
		if err != nil {
			t.Fatalf("tapDir() error: %v", err)
		}
		if got != dir {
			t.Fatalf("tapDir() = %q, want %q", got, dir)
		}
	})
}

// setupTapTest prepares an isolated cwd containing VERSION and the darwin zip
// under bin/, and points TAP_DIR at <root>/homebrew-tap. The tap dir itself is
// NOT created; MkdirAll the returned path when a test needs it to exist.
func setupTapTest(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	t.Chdir(root)
	if err := os.WriteFile(filepath.Join(root, "VERSION"), []byte("0.1.0\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	zipPath := filepath.Join(root, "bin", darwinArtifactName("0.1.0"))
	if err := os.MkdirAll(filepath.Dir(zipPath), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(zipPath, []byte("machina darwin zip"), 0o644); err != nil {
		t.Fatal(err)
	}
	tap := filepath.Join(root, "homebrew-tap")
	t.Setenv("TAP_DIR", tap)
	return tap
}

// zipSHA returns the sha256 of the fake darwin zip written by setupTapTest.
func zipSHA() string {
	sum := sha256.Sum256([]byte("machina darwin zip"))
	return hex.EncodeToString(sum[:])
}

func TestTapCaskCommands(t *testing.T) {
	t.Run("writes the cask without external commands", func(t *testing.T) {
		tap := setupTapTest(t)
		if err := os.MkdirAll(tap, 0o755); err != nil {
			t.Fatal(err)
		}
		f := &fakeRunner{}
		withRunner(t, f)
		if err := TapCask(); err != nil {
			t.Fatalf("TapCask() error: %v", err)
		}
		if len(f.calls) != 0 {
			t.Fatalf("TapCask should not run external commands, got:\n%s", strings.Join(f.calls, "\n"))
		}
		b, err := os.ReadFile(filepath.Join(tap, "Casks", "machina.rb"))
		if err != nil {
			t.Fatalf("read cask: %v", err)
		}
		if want := caskContent("0.1.0", zipSHA()); string(b) != want {
			t.Fatalf("cask content mismatch:\n got: %q\nwant: %q", string(b), want)
		}
	})

	t.Run("missing darwin zip fails with a clear error", func(t *testing.T) {
		tap := setupTapTest(t)
		if err := os.MkdirAll(tap, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.Remove(filepath.Join("bin", darwinArtifactName("0.1.0"))); err != nil {
			t.Fatal(err)
		}
		f := &fakeRunner{}
		withRunner(t, f)
		err := TapCask()
		if err == nil {
			t.Fatal("TapCask() without the darwin zip should fail")
		}
		if !strings.Contains(err.Error(), "builddarwin") {
			t.Fatalf("error should mention `mage builddarwin`, got: %v", err)
		}
		if len(f.calls) != 0 {
			t.Fatalf("no external commands expected, got:\n%s", strings.Join(f.calls, "\n"))
		}
	})

	t.Run("missing tap repo fails with a clear error", func(t *testing.T) {
		setupTapTest(t)
		err := TapCask()
		if err == nil {
			t.Fatal("TapCask() without a tap repo should fail")
		}
		if !strings.Contains(err.Error(), "tapinit") {
			t.Fatalf("error should mention `mage tapinit`, got: %v", err)
		}
	})
}

func TestTapReleaseCommands(t *testing.T) {
	assetURL := "https://github.com/mozey/machina/releases/download/v0.1.0/machina-0.1.0-darwin-universal.zip"

	t.Run("unchanged cask stops after diff --cached --quiet", func(t *testing.T) {
		tap := setupTapTest(t)
		if err := os.MkdirAll(tap, 0o755); err != nil {
			t.Fatal(err)
		}
		f := &fakeRunner{}
		withRunner(t, f)
		if err := TapRelease(); err != nil {
			t.Fatalf("TapRelease() error: %v", err)
		}
		assertCalls(t, f.calls, []string{
			"curl -fIL " + assetURL,
			"git -C " + tap + " add Casks/machina.rb",
			"git -C " + tap + " diff --cached --quiet",
		})
	})

	t.Run("staged changes are committed and pushed", func(t *testing.T) {
		tap := setupTapTest(t)
		if err := os.MkdirAll(tap, 0o755); err != nil {
			t.Fatal(err)
		}
		f := &fakeRunner{failOn: []string{"git -C " + tap + " diff"}}
		withRunner(t, f)
		if err := TapRelease(); err != nil {
			t.Fatalf("TapRelease() error: %v", err)
		}
		assertCalls(t, f.calls, []string{
			"curl -fIL " + assetURL,
			"git -C " + tap + " add Casks/machina.rb",
			"git -C " + tap + " diff --cached --quiet",
			"git -C " + tap + " commit -m machina 0.1.0",
			"git -C " + tap + " push",
		})
	})

	t.Run("draft release fails before any git command", func(t *testing.T) {
		tap := setupTapTest(t)
		if err := os.MkdirAll(tap, 0o755); err != nil {
			t.Fatal(err)
		}
		f := &fakeRunner{failOn: []string{"curl"}}
		withRunner(t, f)
		err := TapRelease()
		if err == nil {
			t.Fatal("TapRelease() with an unreachable asset should fail")
		}
		if !strings.Contains(err.Error(), "publish the draft release first") {
			t.Fatalf("error should mention publishing the draft, got: %v", err)
		}
		for _, c := range f.calls {
			if strings.HasPrefix(c, "git") {
				t.Fatalf("no git commands expected, got:\n%s", strings.Join(f.calls, "\n"))
			}
		}
	})

	t.Run("missing darwin zip fails with a clear error", func(t *testing.T) {
		tap := setupTapTest(t)
		if err := os.MkdirAll(tap, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.Remove(filepath.Join("bin", darwinArtifactName("0.1.0"))); err != nil {
			t.Fatal(err)
		}
		f := &fakeRunner{}
		withRunner(t, f)
		err := TapRelease()
		if err == nil {
			t.Fatal("TapRelease() without the darwin zip should fail")
		}
		if !strings.Contains(err.Error(), "builddarwin") {
			t.Fatalf("error should mention `mage builddarwin`, got: %v", err)
		}
		if len(f.calls) != 0 {
			t.Fatalf("no external commands expected, got:\n%s", strings.Join(f.calls, "\n"))
		}
	})
}

func TestTapInitCommands(t *testing.T) {
	assetURL := "https://github.com/mozey/machina/releases/download/v0.1.0/machina-0.1.0-darwin-universal.zip"

	t.Run("existing repo and dir: seed README then sync", func(t *testing.T) {
		tap := setupTapTest(t)
		if err := os.MkdirAll(tap, 0o755); err != nil {
			t.Fatal(err)
		}
		f := &fakeRunner{}
		withRunner(t, f)
		if err := TapInit(); err != nil {
			t.Fatalf("TapInit() error: %v", err)
		}
		assertCalls(t, f.calls, []string{
			"gh repo view mozey/homebrew-tap",
			"curl -fIL " + assetURL,
			"git -C " + tap + " add Casks/machina.rb",
			"git -C " + tap + " add README.md",
			"git -C " + tap + " diff --cached --quiet",
		})
		b, err := os.ReadFile(filepath.Join(tap, "README.md"))
		if err != nil {
			t.Fatalf("read README: %v", err)
		}
		wantReadme := `Homebrew tap for mozey's projects.

- **[machina](https://github.com/mozey/machina)**

  ` + "```sh" + `
  brew install --cask --no-quarantine mozey/tap/machina
  ` + "```" + `
`
		if string(b) != wantReadme {
			t.Fatalf("README mismatch:\n got: %q\nwant: %q", string(b), wantReadme)
		}
	})

	t.Run("absent repo is created on GitHub", func(t *testing.T) {
		tap := setupTapTest(t)
		if err := os.MkdirAll(tap, 0o755); err != nil {
			t.Fatal(err)
		}
		f := &fakeRunner{failOn: []string{"gh repo view"}}
		withRunner(t, f)
		if err := TapInit(); err != nil {
			t.Fatalf("TapInit() error: %v", err)
		}
		found := false
		for _, c := range f.calls {
			if c == "gh repo create mozey/homebrew-tap --public" {
				found = true
			}
		}
		if !found {
			t.Fatalf("expected gh repo create, got:\n%s", strings.Join(f.calls, "\n"))
		}
	})

	t.Run("absent local dir is cloned", func(t *testing.T) {
		tap := setupTapTest(t)
		f := &fakeRunner{}
		withRunner(t, f)
		if err := TapInit(); err != nil {
			t.Fatalf("TapInit() error: %v", err)
		}
		assertCalls(t, f.calls, []string{
			"gh repo view mozey/homebrew-tap",
			"git clone https://github.com/mozey/homebrew-tap " + tap,
			"curl -fIL " + assetURL,
			"git -C " + tap + " add Casks/machina.rb",
			"git -C " + tap + " add README.md",
			"git -C " + tap + " diff --cached --quiet",
		})
	})
}
