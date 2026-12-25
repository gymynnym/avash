package avatar

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestResolveAndLoad(t *testing.T) {
	dir := t.TempDir()
	weatherDir := filepath.Join(dir, "weather")
	if err := os.MkdirAll(weatherDir, 0o750); err != nil {
		t.Fatal(err)
	}
	jpgPath := filepath.Join(weatherDir, "rain.jpg")
	pngPath := filepath.Join(weatherDir, "rain.png")
	if err := os.WriteFile(jpgPath, []byte("jpg-data"), 0o600); err != nil {
		t.Fatal(err)
	}

	resolved, found, err := Resolve(dir, "weather", "rain")
	if err != nil || !found || resolved != jpgPath {
		t.Fatalf("expected %q, got %q (found=%v, err=%v)", jpgPath, resolved, found, err)
	}

	if err := os.WriteFile(pngPath, []byte("png-data"), 0o600); err != nil {
		t.Fatal(err)
	}
	resolved, found, err = Resolve(dir, "weather", "rain")
	if err != nil || !found || resolved != pngPath {
		t.Fatalf("expected png precedence %q, got %q (found=%v, err=%v)", pngPath, resolved, found, err)
	}

	img, err := Load(pngPath, "weather", "rain")
	if err != nil {
		t.Fatalf("failed to load image: %v", err)
	}
	if len(img.Hash) != 64 {
		t.Fatalf("expected 64-char sha256 hash, got %q", img.Hash)
	}
	if !strings.HasPrefix(img.Tag, "avash:weather/rain:") {
		t.Fatalf("unexpected image tag %q", img.Tag)
	}
}

func TestResolveRejectsTraversalAndListsKeys(t *testing.T) {
	dir := t.TempDir()
	if _, _, err := Resolve(dir, "random", "../outside"); err == nil {
		t.Fatal("expected traversal key to fail")
	}

	randomDir := filepath.Join(dir, "random")
	if err := os.MkdirAll(randomDir, 0o750); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"b.png", "a.webp", "notes.txt", "c.jpg", "d.avif", "e.gif"} {
		if err := os.WriteFile(filepath.Join(randomDir, name), []byte("x"), 0o600); err != nil {
			t.Fatal(err)
		}
	}

	keys, err := ListKeys(dir, "random")
	if err != nil {
		t.Fatalf("ListKeys failed: %v", err)
	}
	want := []string{"a", "b", "c", "d", "e"}
	if !slices.Equal(keys, want) {
		t.Fatalf("ListKeys = %v, want %v", keys, want)
	}
}
