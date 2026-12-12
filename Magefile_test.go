//go:build mage

package main

import (
	"fmt"
	"strings"
	"testing"
)

// runCommand is declared in Magefile.go with the exec-based default; tests
// swap it via withRunner below.

// fakeRunner records every invocation and can simulate the git tag check.
type fakeRunner struct {
	calls            []string
	revParseSucceeds bool
}

func (f *fakeRunner) run(name string, args ...string) error {
	f.calls = append(f.calls, name+" "+strings.Join(args, " "))
	if name == "git" && len(args) > 0 && args[0] == "rev-parse" && !f.revParseSucceeds {
		return fmt.Errorf("exit status 1 (tag absent)")
	}
	return nil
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
			"gh release create v0.1.0 --draft --generate-notes --title machina v0.1.0 bin/machina-0.1.0-darwin-universal.zip bin/machina-0.1.0-windows-amd64.exe bin/machina-0.1.0-linux-amd64",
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
