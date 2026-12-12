//go:build mage

package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"testing"
)

// captureStdout runs fn with os.Stdout redirected to a pipe and returns what
// it printed, so tests can assert on user-facing output ("Permissions
// Granted", pane-open notices).
func captureStdout(t *testing.T, fn func()) string {
	t.Helper()
	prev := os.Stdout
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatalf("os.Pipe: %v", err)
	}
	os.Stdout = w
	defer func() { os.Stdout = prev }()
	fn()
	if err := w.Close(); err != nil {
		t.Fatalf("close pipe: %v", err)
	}
	out, err := io.ReadAll(r)
	if err != nil {
		t.Fatalf("read pipe: %v", err)
	}
	return string(out)
}

// queueRunner fakes runCaptured: each call pops the next canned response.
type queueRunner struct {
	resp  []captured
	calls []string
}

type captured struct {
	out string
	err error
}

func (q *queueRunner) run(name string, args ...string) (string, error) {
	q.calls = append(q.calls, name+" "+strings.Join(args, " "))
	if len(q.resp) == 0 {
		return "", fmt.Errorf("unexpected %s call", name)
	}
	r := q.resp[0]
	q.resp = q.resp[1:]
	return r.out, r.err
}

func withQueue(t *testing.T, q *queueRunner) {
	t.Helper()
	prev := runCaptured
	runCaptured = q.run
	t.Cleanup(func() { runCaptured = prev })
}

// hostDetectionResponses fakes the parent-chain walk resolving to the given
// bundle id, via an .app binary ancestor. The walk starts at os.Getpid(),
// whose ps output is faked too, so the canned sequence is identical wherever
// tests run: ppid of mage, comm of that ancestor, ppid of the ancestor
// (launchd, stopping the walk), then the Info.plist read.
func hostDetectionResponses(bundle string) []captured {
	return []captured{
		{out: "42"},
		{out: "/Applications/Some.app/Contents/MacOS/some"},
		{out: "1"},
		{out: bundle},
	}
}

func TestHostAppBundle(t *testing.T) {
	q := &queueRunner{resp: hostDetectionResponses("com.googlecode.iterm2")}
	withQueue(t, q)
	host, err := hostAppBundle()
	if err != nil {
		t.Fatalf("hostAppBundle() error: %v", err)
	}
	if host != "com.googlecode.iterm2" {
		t.Fatalf("hostAppBundle() = %q, want %q", host, "com.googlecode.iterm2")
	}
	if len(q.calls) != 4 {
		t.Fatalf("got %d calls, want 4:\n%s", len(q.calls), strings.Join(q.calls, "\n"))
	}
	for i, tool := range []string{"ps", "ps", "ps", "plutil"} {
		if !strings.HasPrefix(q.calls[i], tool+" ") {
			t.Errorf("call %d = %q, want %s", i, q.calls[i], tool)
		}
	}
}

func TestHostAppBundleNotAnApp(t *testing.T) {
	// Chain with no .app binary and no resolvable server vendor (e.g. an ssh
	// session via launchd): detection must fail with a clear error instead of
	// guessing a bundle id.
	q := &queueRunner{resp: []captured{
		{out: "42"},
		{out: "/sbin/launchd"},
		{out: "1"},
		{err: errors.New("pgrep: no match")}, // vendor-hint lookup finds nothing
	}}
	withQueue(t, q)
	if _, err := hostAppBundle(); err == nil {
		t.Fatal("hostAppBundle() with no app ancestor should fail")
	}
}

func TestHostAppBundleFromServerProcess(t *testing.T) {
	// iTerm2 3.7+ runs shells under a detached server outside the app bundle
	// (~/Library/Application Support/iTerm2/iTermServer-3.7.7). Detection must
	// derive the vendor from the server path, find the running iTerm app, and
	// read its bundle id.
	q := &queueRunner{resp: []captured{
		{out: "42"}, // ppid of mage
		{out: "/Users/u/Library/Application Support/iTerm2/iTermServer-3.7.7"}, // comm of 42: server, not an .app
		{out: "1"},          // ppid of 42 -> stop
		{out: "101\n102\n"}, // pgrep -f iTerm2
		{out: "/Applications/iTerm.app/Contents/MacOS/iTerm2"}, // comm of 101: the GUI app
		{out: "/usr/bin/csh"},          // comm of 102: no .app, skipped
		{out: "com.googlecode.iterm2"}, // CFBundleIdentifier
	}}
	withQueue(t, q)
	host, err := hostAppBundle()
	if err != nil {
		t.Fatalf("hostAppBundle() error: %v", err)
	}
	if host != "com.googlecode.iterm2" {
		t.Fatalf("hostAppBundle() = %q, want %q", host, "com.googlecode.iterm2")
	}
}

func TestHostAppBundleEnvOverride(t *testing.T) {
	t.Setenv("PERMS_HOST_BUNDLE", "com.example.overridden")
	// An empty queue: any executed command would error, so returning the
	// override without touching ps/pgrep/plutil is the point.
	q := &queueRunner{}
	withQueue(t, q)
	host, err := hostAppBundle()
	if err != nil {
		t.Fatalf("hostAppBundle() error: %v", err)
	}
	if host != "com.example.overridden" {
		t.Fatalf("hostAppBundle() = %q, want the PERMS_HOST_BUNDLE override", host)
	}
}

func TestHostAppBundleAmbiguousServer(t *testing.T) {
	// Two distinct app bundles matching the vendor: refuse to guess.
	q := &queueRunner{resp: []captured{
		{out: "42"},
		{out: "/Users/u/Library/Application Support/iTerm2/iTermServer-3.7.7"},
		{out: "1"},
		{out: "101\n102\n"},
		{out: "/Applications/iTerm.app/Contents/MacOS/iTerm2"},
		{out: "/opt/Other.app/Contents/MacOS/iTerm2"},
	}}
	withQueue(t, q)
	if _, err := hostAppBundle(); err == nil {
		t.Fatal("hostAppBundle() with ambiguous candidates should fail")
	}
}

// withRecordingOpens redirects runCommand so open calls are recorded.
func withRecordingOpens(t *testing.T) *[]string {
	t.Helper()
	var opens []string
	prev := runCommand
	runCommand = func(name string, args ...string) error {
		if name == "open" {
			opens = append(opens, args[0])
			return nil
		}
		return errors.New("unexpected non-open call")
	}
	t.Cleanup(func() { runCommand = prev })
	return &opens
}

func TestRecordingPermsGrantAllGranted(t *testing.T) {
	opens := withRecordingOpens(t)

	resp := append(hostDetectionResponses("dev.zed.Zed"),
		captured{out: "63"},   // automation probe (System Events count)
		captured{out: "true"}, // AXIsProcessTrusted
		captured{out: "true"}, // CGPreflightScreenCaptureAccess
	)
	q := &queueRunner{resp: resp}
	withQueue(t, q)

	out := captureStdout(t, func() {
		if err := RecordingPermsGrant(); err != nil {
			t.Fatalf("RecordingPermsGrant() error: %v", err)
		}
	})
	if !strings.Contains(out, "Permissions Granted") {
		t.Errorf("output missing \"Permissions Granted\":\n%s", out)
	}
	if len(*opens) != 0 {
		t.Errorf("opened a pane although every check passed: %v", *opens)
	}
}

func TestRecordingPermsGrantOpensPanelsForMissing(t *testing.T) {
	opens := withRecordingOpens(t)

	resp := append(hostDetectionResponses("dev.zed.Zed"),
		captured{err: errors.New("not allowed assistive access")}, // automation probe denied
		captured{out: "false"}, // AXIsProcessTrusted
		captured{out: "false"}, // CGPreflight
	)
	q := &queueRunner{resp: resp}
	withQueue(t, q)

	out := captureStdout(t, func() {
		if err := RecordingPermsGrant(); err != nil {
			t.Fatalf("RecordingPermsGrant() error: %v", err)
		}
	})
	wantOpens := []string{
		"x-apple.systempreferences:com.apple.preference.security?Privacy_Automation",
		"x-apple.systempreferences:com.apple.preference.security?Privacy_Accessibility",
		"x-apple.systempreferences:com.apple.preference.security?Privacy_ScreenCapture",
	}
	if len(*opens) != len(wantOpens) {
		t.Fatalf("got %d opens, want %d:\n%s", len(*opens), len(wantOpens), strings.Join(*opens, "\n"))
	}
	for i, w := range wantOpens {
		if (*opens)[i] != w {
			t.Errorf("open %d = %q, want %q", i, (*opens)[i], w)
		}
	}
	if strings.Contains(out, "Permissions Granted") {
		t.Errorf("must not print \"Permissions Granted\" while permissions are missing:\n%s", out)
	}
	if !strings.Contains(out, "toggle dev.zed.Zed on") {
		t.Errorf("missing-permission instructions must name the detected host:\n%s", out)
	}
}

func TestRecordingPermsGrantForeignHostRunsChecks(t *testing.T) {
	// The checks measure the app hosting the terminal that runs mage —
	// whatever it is. From iTerm2 they must run and report iTerm2's state,
	// with pane-open instructions naming iTerm2.
	opens := withRecordingOpens(t)

	resp := append(hostDetectionResponses("com.googlecode.iterm2"),
		captured{out: "63"},    // automation probe granted for iTerm2
		captured{out: "false"}, // AXIsProcessTrusted: iTerm2 lacks it
		captured{out: "false"}, // CGPreflight: iTerm2 lacks it
	)
	q := &queueRunner{resp: resp}
	withQueue(t, q)

	out := captureStdout(t, func() {
		if err := RecordingPermsGrant(); err != nil {
			t.Fatalf("RecordingPermsGrant() error: %v", err)
		}
	})
	if len(*opens) != 2 {
		t.Fatalf("got %d opens, want 2 (accessibility, screen-recording):\n%s", len(*opens), strings.Join(*opens, "\n"))
	}
	if strings.Contains(out, "Permissions Granted") {
		t.Errorf("must not print \"Permissions Granted\" while permissions are missing:\n%s", out)
	}
	if !strings.Contains(out, "toggle com.googlecode.iterm2 on") {
		t.Errorf("instructions must name the detected host:\n%s", out)
	}
}

func TestRecordingPermsGrantChecksWithoutHostName(t *testing.T) {
	// Detection failing must not block the checks: they are valid for the
	// real host even when we cannot name it.
	opens := withRecordingOpens(t)

	q := &queueRunner{resp: []captured{
		{err: errors.New("ps exploded")}, // host detection fails
		{out: "63"},                      // automation probe granted
		{out: "true"},                    // AXIsProcessTrusted
		{out: "true"},                    // CGPreflight
	}}
	withQueue(t, q)

	out := captureStdout(t, func() {
		if err := RecordingPermsGrant(); err != nil {
			t.Fatalf("RecordingPermsGrant() error: %v", err)
		}
	})
	if !strings.Contains(out, "Permissions Granted") {
		t.Errorf("output missing \"Permissions Granted\":\n%s", out)
	}
	if len(*opens) != 0 {
		t.Errorf("opened a pane although every check passed: %v", *opens)
	}
}

func TestRecordingPermsRevokeResetsDetectedHost(t *testing.T) {
	// Revoke is host-relative: run from iTerm2 it resets iTerm2's grants,
	// run from Zed it resets Zed's — never anything else.
	for _, bundle := range []string{"com.googlecode.iterm2", "dev.zed.Zed"} {
		t.Run(bundle, func(t *testing.T) {
			q := &queueRunner{resp: hostDetectionResponses(bundle)}
			withQueue(t, q)
			f := &fakeRunner{}
			withRunner(t, f)
			if err := RecordingPermsRevoke(); err != nil {
				t.Fatalf("RecordingPermsRevoke() error: %v", err)
			}
			want := []string{
				"tccutil reset ScreenCapture " + bundle,
				"tccutil reset Accessibility " + bundle,
				"tccutil reset AppleEvents " + bundle,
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
	}
}

func TestRecordingPermsRevokeHostDetectionFailure(t *testing.T) {
	// Without a host bundle id there is nothing safe to reset: revoke must
	// fail with a clear error and not run tccutil at all.
	q := &queueRunner{resp: []captured{{err: errors.New("ps exploded")}}}
	withQueue(t, q)
	f := &fakeRunner{}
	withRunner(t, f)
	if err := RecordingPermsRevoke(); err == nil {
		t.Fatal("revoke without host detection should fail")
	}
	if len(f.calls) != 0 {
		t.Fatalf("tccutil must not run without a detected host, got %v", f.calls)
	}
}
