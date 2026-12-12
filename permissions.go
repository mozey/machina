//go:build mage

package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
)

// permissions.go holds mage targets for the macOS TCC permissions the demo
// recording needs (Automation, Accessibility, Screen Recording). TCC grants
// attach to the *host app* of the terminal that runs mage — not to a shell or
// thread — so both targets are host-relative: they always operate on exactly
// that app (check/open its panes, or reset its grants) and never on anything
// else. Run grant from the same terminal as `mage demovideo` and the grants
// land where the recording needs them, whichever terminal that is.

// runCaptured runs a command and returns its trimmed stdout. Like runCommand,
// it is a hook so tests can simulate check output without executing tools.
var runCaptured = execCaptured

func execCaptured(name string, args ...string) (string, error) {
	out, err := exec.Command(name, args...).Output()
	if err != nil {
		return "", fmt.Errorf("%s %s: %w", name, strings.Join(args, " "), err)
	}
	return strings.TrimSpace(string(out)), nil
}

// grantedFromOutput interprets the boolean-ish output of the JXA/swift
// permission checks ("true"/"1" mean granted).
func grantedFromOutput(out string) bool {
	switch strings.ToLower(strings.TrimSpace(out)) {
	case "true", "1":
		return true
	default:
		return false
	}
}

// checkAutomation reports whether Zed may send Apple Events to System Events.
// The probe (counting processes) doubles as the grant UX: when the permission
// is missing, macOS blocks the call until the user answers its consent
// dialog.
func checkAutomation() (bool, error) {
	// Output is irrelevant (a process count); exit 0 means granted. When the
	// permission is missing, the call blocks on the consent dialog, so a
	// user's Allow converts directly into a granted result.
	if _, err := runCaptured("osascript", "-e", `tell application "System Events" to count processes`); err != nil {
		return false, err
	}
	return true, nil
}

// checkAccessibility reports whether Zed has assistive access (needed for
// scripted keystrokes/clicks). AXIsProcessTrusted never prompts.
func checkAccessibility() (bool, error) {
	out, err := runCaptured("osascript", "-l", "JavaScript", "-e",
		`ObjC.import("ApplicationServices"); $.AXIsProcessTrusted()`)
	if err != nil {
		return false, err
	}
	return grantedFromOutput(out), nil
}

// checkScreenRecording reports whether Zed may capture the screen (needed for
// screencapture). CGPreflightScreenCaptureAccess never prompts; the JXA
// bridge does not expose it, so the check goes through a swift one-liner.
func checkScreenRecording() (bool, error) {
	out, err := runCaptured("swift", "-e",
		`import CoreGraphics; print(CGPreflightScreenCaptureAccess())`)
	if err != nil {
		return false, err
	}
	return grantedFromOutput(out), nil
}

// permsHostBundleEnv lets the user pin the host app explicitly, overriding
// detection (useful for server-style terminals detection cannot resolve).
const permsHostBundleEnv = "PERMS_HOST_BUNDLE"

// hostAppBundle resolves the bundle id of the GUI app whose TCC grants govern
// this process tree. Detection order:
//
//  1. PERMS_HOST_BUNDLE env override (always wins).
//  2. Walk the parent-process chain to the topmost ancestor; if it is an .app
//     binary, read its bundle id (Zed's agent terminal, Terminal.app, ...).
//  3. Server-style terminals keep shells under a detached process outside the
//     app bundle (iTerm2 3.7+: ~/Library/Application Support/iTerm2/
//     iTermServer-3.7.7). The server path names its vendor, so find running
//     app binaries whose path contains the vendor and accept exactly one
//     distinct .app bundle — ambiguity aborts rather than guesses.
func hostAppBundle() (string, error) {
	if override := strings.TrimSpace(os.Getenv(permsHostBundleEnv)); override != "" {
		return override, nil
	}
	pid := os.Getpid()
	comm := ""
	for i := 0; i < 64; i++ {
		out, err := runCaptured("ps", "-o", "ppid=", "-p", strconv.Itoa(pid))
		if err != nil {
			return "", fmt.Errorf("walk process chain: %w", err)
		}
		ppid, err := strconv.Atoi(strings.TrimSpace(out))
		if err != nil || ppid <= 1 {
			break
		}
		pid = ppid
		if c, err := runCaptured("ps", "-o", "comm=", "-p", strconv.Itoa(pid)); err == nil {
			comm = strings.TrimSpace(c)
		}
	}
	// Case 2: the topmost ancestor is the host app's binary, e.g.
	// /Applications/Zed.app/Contents/MacOS/zed.
	if idx := strings.LastIndex(comm, ".app/"); idx >= 0 {
		return bundleIDFromAppPath(comm[:idx+4])
	}
	// Case 3: server-style terminal outside any .app bundle.
	hint := serverVendorHint(comm)
	if hint == "" {
		return "", fmt.Errorf("no .app ancestor in the process chain (topmost: %q); run this target from a GUI terminal or set %s=<bundle-id>", comm, permsHostBundleEnv)
	}
	out, err := runCaptured("pgrep", "-f", hint)
	if err != nil {
		return "", fmt.Errorf("find the app behind server process %q: pgrep %s failed: %w", comm, hint, err)
	}
	seen := map[string]bool{}
	var bundles []string
	for _, f := range strings.Fields(out) {
		c, err := runCaptured("ps", "-o", "comm=", "-p", f)
		if err != nil {
			continue // pid vanished between pgrep and ps
		}
		c = strings.TrimSpace(c)
		i := strings.LastIndex(c, ".app/")
		if i < 0 || !strings.Contains(c, hint) {
			continue
		}
		bp := c[:i+4]
		if !seen[bp] {
			seen[bp] = true
			bundles = append(bundles, bp)
		}
	}
	if len(bundles) != 1 {
		return "", fmt.Errorf("could not resolve the host app for server process %q (vendor %q): %d candidate .app bundles %v — run this target from a GUI terminal or set %s=<bundle-id>",
			comm, hint, len(bundles), bundles, permsHostBundleEnv)
	}
	return bundleIDFromAppPath(bundles[0])
}

// bundleIDFromAppPath reads the CFBundleIdentifier of an .app bundle.
func bundleIDFromAppPath(bundlePath string) (string, error) {
	out, err := runCaptured("plutil", "-extract", "CFBundleIdentifier", "raw", filepath.Join(bundlePath, "Contents", "Info.plist"))
	if err != nil {
		return "", fmt.Errorf("read bundle id of %s: %w", bundlePath, err)
	}
	return out, nil
}

// serverVendorHint extracts a search hint from a server-style terminal's
// binary path, e.g. ".../Application Support/iTerm2/iTermServer-3.7.7" ->
// "iTerm2" (the directory the server lives in).
func serverVendorHint(serverComm string) string {
	vendor := filepath.Base(filepath.Dir(serverComm))
	if vendor == "." || vendor == string(filepath.Separator) {
		return ""
	}
	return vendor
}

// permsPane is a System Settings privacy pane, reachable via an
// x-apple.systempreferences deep link so the user lands directly on the
// toggle instead of searching for it.
type permsPane struct {
	name string
	url  string
}

var permsPanes = map[string]permsPane{
	"automation":       {"Automation", "x-apple.systempreferences:com.apple.preference.security?Privacy_Automation"},
	"accessibility":    {"Accessibility", "x-apple.systempreferences:com.apple.preference.security?Privacy_Accessibility"},
	"screen-recording": {"Screen Recording", "x-apple.systempreferences:com.apple.preference.security?Privacy_ScreenCapture"},
}

func openPermsPane(key string) error {
	p, ok := permsPanes[key]
	if !ok {
		return fmt.Errorf("unknown perms pane %q", key)
	}
	return runCommand("open", p.url)
}

// permsChecklist is every permission the demo pipeline needs, in the order
// the grant flow reports them. When a check fails, the matching pane opens.
var permsChecklist = []struct {
	pane  string
	check func() (bool, error)
}{
	{"automation", checkAutomation},
	{"accessibility", checkAccessibility},
	{"screen-recording", checkScreenRecording},
}

// RecordingPermsGrant verifies the permissions the demo pipeline needs and,
// for any missing one, opens the matching System Settings pane so the user
// can toggle the grant. macOS has no supported way to grant TCC permissions
// silently from the terminal (tccutil can only reset), so the toggles stay
// manual. Prints "Permissions Granted" when every check passes.
func RecordingPermsGrant() error {
	if runtime.GOOS != "darwin" {
		return fmt.Errorf("perms targets need macOS (tccutil); this host is %s", runtime.GOOS)
	}
	// The checks measure the app hosting THIS terminal whatever it is;
	// detection only names it, so a detection failure must not block them.
	host, hostErr := hostAppBundle()
	var hostLabel string
	if hostErr != nil {
		hostLabel = "this terminal's host app"
		fmt.Printf("Checking permissions for this terminal's host app (could not identify it: %v)\n", hostErr)
	} else {
		hostLabel = host
		fmt.Printf("Checking permissions for the terminal host: %s\n", host)
	}
	var missing []string
	for _, pc := range permsChecklist {
		p := permsPanes[pc.pane]
		granted, err := pc.check()
		switch {
		case err != nil:
			fmt.Printf("==> %s: could not check (%v); opening the pane so you can verify\n", pc.pane, err)
			missing = append(missing, pc.pane)
			if err := openPermsPane(pc.pane); err != nil {
				return err
			}
		case granted:
			fmt.Printf("==> %s: granted\n", p.name)
		default:
			fmt.Printf("==> %s: NOT granted; opening System Settings > Privacy & Security > %s — toggle %s on\n",
				pc.pane, p.name, hostLabel)
			missing = append(missing, pc.pane)
			if err := openPermsPane(pc.pane); err != nil {
				return err
			}
		}
	}
	if len(missing) == 0 {
		fmt.Println("Permissions Granted")
		return nil
	}
	fmt.Printf("Toggle %s in the pane(s) above, then re-run \"mage recordingPermsGrant\" to verify.\n", hostLabel)
	return nil
}

// RecordingPermsRevoke resets the TCC permissions the demo pipeline uses for
// the terminal host running mage (e.g. Zed from the agent thread, iTerm2 from
// a regular terminal). Run it after recording to undo that host's grants.
func RecordingPermsRevoke() error {
	if runtime.GOOS != "darwin" {
		return fmt.Errorf("perms targets need macOS (tccutil); this host is %s", runtime.GOOS)
	}
	// tccutil resets need an explicit bundle id, so the host must be
	// identifiable: failing detection aborts instead of guessing what to
	// reset.
	host, err := hostAppBundle()
	if err != nil {
		return fmt.Errorf("identify terminal host: %w", err)
	}
	fmt.Printf("Resetting permissions granted to the terminal host: %s\n", host)
	for _, svc := range []string{"ScreenCapture", "Accessibility", "AppleEvents"} {
		if err := runCommand("tccutil", "reset", svc, host); err != nil {
			return fmt.Errorf("tccutil reset %s %s: %w", svc, host, err)
		}
	}
	return nil
}
