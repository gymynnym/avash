package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestAllowedCJKPaths(t *testing.T) {
	cases := []struct {
		path    string
		allowed bool
	}{
		{"docs/ARCHITECTURE.md", false},
		{"docs/ARCHITECTURE.ko-KR.md", true},
		{"docs/features/events/_index.md", false},
		{"docs/features/events/_index.ko-KR.md", true},
		{"docs/README.ja-JP.md", true},
		{"docs/CONTRIBUTING.zh-CN.md", true},
		{"scripts/hooks/README.md", false},
		{"scripts/hooks/README.ko-KR.md", true},
		{"docs/config.toml", false},
		{"ARCHITECTURE.md", false},
		{"examples/avash.toml", false},
		{"cmd/avash/main.go", false},
		{".github/workflows/pr-policy.yml", false},
		{"docs-extra/readme.md", false},
	}
	for _, tc := range cases {
		if got := isAllowedCJKPath(tc.path); got != tc.allowed {
			t.Errorf("isAllowedCJKPath(%q) = %v, want %v", tc.path, got, tc.allowed)
		}
	}
}

func TestIsCJK(t *testing.T) {
	disallowed := []rune{
		'\ud55c',
		'\u3131',
		'\u4e2d',
		'\u3042',
		'\u30a2',
		'\u3002',
		'\uff08',
	}
	for _, r := range disallowed {
		if !isCJK(r) {
			t.Errorf("expected U+%04X to be classified as CJK", r)
		}
	}

	allowed := []rune{'a', 'Z', '0', ' ', '\u00e9', '\u00d7', '\u2014', '\u2026', '\U0001f3b5'}
	for _, r := range allowed {
		if isCJK(r) {
			t.Errorf("expected U+%04X not to be classified as CJK", r)
		}
	}
}

func TestCheckCJKPolicy(t *testing.T) {
	root := t.TempDir()
	if output, err := exec.Command("git", "init", "-q", root).CombinedOutput(); err != nil {
		t.Fatalf("failed to initialize temporary repository: %v\n%s", err, output)
	}

	mustWrite := func(rel string, data []byte) {
		t.Helper()
		full := filepath.Join(root, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(full), 0o750); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, data, 0o600); err != nil {
			t.Fatal(err)
		}
	}

	mustWrite("docs/guide.ko-KR.md", []byte("# \ud55c\uae00 \ubb38\uc11c\n"))
	mustWrite("docs/guide.md", []byte("# English guide\n"))
	mustWrite("examples/avash.toml", []byte("[event]\npriority = [\"weather\"]\n"))
	mustWrite("avatars/sample.bin", []byte{0x00, 0xea, 0xb0, 0x80})

	if err := checkCJKPolicy(root); err != nil {
		t.Fatalf("expected valid repository to pass, got: %v", err)
	}

	mustWrite("examples/avash.toml", []byte("# \uc124\uc815\n[event]\n"))

	err := checkCJKPolicy(root)
	if err == nil {
		t.Fatal("expected CJK violations to fail validation")
	}
	msg := err.Error()
	if !strings.Contains(msg, "examples/avash.toml:1:3:") {
		t.Errorf("expected avash.toml violation in error, got:\n%s", msg)
	}
}

func TestCheckCJKFileLongFinalLine(t *testing.T) {
	root := t.TempDir()
	content := "first\r\n" + strings.Repeat("a", 70000) + "\u00e9\ud55c"
	if err := os.WriteFile(filepath.Join(root, "guide.md"), []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	failures, err := checkCJKFile(root, "guide.md")
	if err != nil {
		t.Fatal(err)
	}
	if len(failures) != 1 || failures[0] != "guide.md:2:70002: disallowed CJK character U+D55C" {
		t.Fatalf("unexpected CJK diagnostics: %v", failures)
	}
}
