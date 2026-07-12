package cli

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/wonderjl/no-mistakes/internal/types"
)

// TestAbsGatePathRecoversFromPoisonedHookPWD reproduces the "invalid gate
// path: ." failure. The post-receive hook derives the gate path from its
// shell's logical pwd, which adopts the PUSHER's $PWD across receive-pack's
// chdir into the bare repo — a pusher spawned with PWD=. makes the hook send
// --gate ".". The notify-push process itself runs with cwd = the gate bare
// repo, so absolutizing here recovers the real path even when the hook's
// shell (and the inherited $PWD) are poisoned: Go's os.Getwd only trusts an
// absolute $PWD and otherwise asks the kernel.
func TestAbsGatePathRecoversFromPoisonedHookPWD(t *testing.T) {
	gateDir := t.TempDir()
	t.Chdir(gateDir)
	t.Setenv("PWD", ".")

	got := absGatePath(".")
	if !filepath.IsAbs(got) {
		t.Fatalf("absGatePath(%q) = %q, want an absolute path", ".", got)
	}
	wantInfo, err := os.Stat(gateDir)
	if err != nil {
		t.Fatal(err)
	}
	gotInfo, err := os.Stat(got)
	if err != nil {
		t.Fatalf("absGatePath result %q not statable: %v", got, err)
	}
	if !os.SameFile(wantInfo, gotInfo) {
		t.Fatalf("absGatePath(%q) = %q, want the gate dir %q", ".", got, gateDir)
	}
}

func TestAbsGatePathKeepsAbsolutePaths(t *testing.T) {
	in := filepath.Join(string(filepath.Separator), "gate", "repos", "abc123.git")
	if got := absGatePath(in); got != in {
		t.Fatalf("absGatePath(%q) = %q, want unchanged", in, got)
	}
}

func TestParseSkipPushOptions(t *testing.T) {
	got, err := parseSkipPushOptions([]string{
		"ci.skip",
		"no-mistakes.skip=test,lint",
	})
	if err != nil {
		t.Fatalf("parseSkipPushOptions() error = %v", err)
	}
	want := []types.StepName{types.StepTest, types.StepLint}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("parseSkipPushOptions() = %v, want %v", got, want)
	}
}

func TestParseSkipPushOptionsRejectsUnknownStep(t *testing.T) {
	_, err := parseSkipPushOptions([]string{"no-mistakes.skip=test,deploy"})
	if err == nil {
		t.Fatal("expected unknown step to fail")
	}
}

func TestFormatSkipPushOptions(t *testing.T) {
	got := formatSkipPushOptions([]types.StepName{types.StepTest, types.StepLint})
	want := []string{"no-mistakes.skip=test,lint"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("formatSkipPushOptions() = %v, want %v", got, want)
	}
}

func TestIntentPushOptionRoundTrip(t *testing.T) {
	// Multi-line, comma- and colon-bearing intent must survive the
	// line-oriented push-option transport intact.
	intent := "add retry to the uploader\n\nwhy: flaky network, commas, colons: ok"
	opt := formatIntentPushOption(intent)
	if opt == "" {
		t.Fatal("formatIntentPushOption returned empty for a non-empty intent")
	}
	got, err := parseIntentPushOptions([]string{"no-mistakes.skip=test", opt})
	if err != nil {
		t.Fatalf("parseIntentPushOptions() error = %v", err)
	}
	if got != intent {
		t.Fatalf("round-trip mismatch:\n got %q\nwant %q", got, intent)
	}
}

func TestFormatIntentPushOptionEmpty(t *testing.T) {
	if got := formatIntentPushOption("   "); got != "" {
		t.Fatalf("formatIntentPushOption(blank) = %q, want empty", got)
	}
}

func TestParseIntentPushOptionsNone(t *testing.T) {
	got, err := parseIntentPushOptions([]string{"no-mistakes.skip=test", "ci.skip"})
	if err != nil {
		t.Fatalf("parseIntentPushOptions() error = %v", err)
	}
	if got != "" {
		t.Fatalf("parseIntentPushOptions(no intent) = %q, want empty", got)
	}
}
