package generate

import (
	"fmt"
	"image"
	"image/color"
	"image/gif"
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"github.com/gen2brain/avif"

	"github.com/gymynnym/avash/internal/config"
)

func writeSolidPNG(t *testing.T, path string, width, height int, col color.NRGBA) {
	t.Helper()
	img := image.NewNRGBA(image.Rect(0, 0, width, height))
	for y := range height {
		for x := range width {
			img.SetNRGBA(x, y, col)
		}
	}
	saveTestPNG(t, path, img)
}

func saveTestPNG(t *testing.T, path string, img image.Image) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		t.Fatal(err)
	}
	file, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = file.Close() }()
	if err := png.Encode(file, img); err != nil {
		t.Fatal(err)
	}
}

func TestCompositeAlphaBlendingAndResize(t *testing.T) {
	base := image.NewNRGBA(image.Rect(0, 0, 64, 64))
	for y := range 64 {
		for x := range 64 {
			base.SetNRGBA(x, y, color.NRGBA{R: 0, G: 0, B: 200, A: 255})
		}
	}

	overlay := image.NewNRGBA(image.Rect(0, 0, 32, 32))
	for y := range 32 {
		for x := range 16 {
			overlay.SetNRGBA(x, y, color.NRGBA{R: 200, G: 0, B: 0, A: 128})
		}
	}

	composed := Composite(base, overlay)
	if composed.Bounds().Dx() != 64 || composed.Bounds().Dy() != 64 {
		t.Fatalf("expected 64x64 composed image, got %v", composed.Bounds())
	}

	blended := composed.NRGBAAt(10, 32)
	if blended.R < 80 || blended.R > 120 || blended.B < 80 || blended.B > 120 || blended.A != 255 {
		t.Fatalf("expected alpha-blended purple pixel on left half, got %+v", blended)
	}

	untouched := composed.NRGBAAt(54, 32)
	if untouched != (color.NRGBA{R: 0, G: 0, B: 200, A: 255}) {
		t.Fatalf("expected original blue pixel under transparent right half, got %+v", untouched)
	}
}

func TestPlanCalendarTargets(t *testing.T) {
	for _, tc := range []struct {
		event   string
		options string
		want    []string
	}{
		{"month", "", config.ValidMonths},
		{"month", `allowed = ["dec", "jan"]`, []string{"dec", "jan"}},
		{"month", "enabled = false", nil},
		{"leap_day", "", []string{"leap_day", "leap_year"}},
		{"leap_day", `allowed = ["leap_day"]`, []string{"leap_day"}},
		{"leap_day", "enabled = false", nil},
		{"moon_phase", "", config.ValidMoonPhases},
		{"moon_phase", `allowed = ["full_moon", "new_moon"]`, []string{"full_moon", "new_moon"}},
		{"moon_phase", "enabled = false", nil},
	} {
		base := fmt.Sprintf("[event]\npriority = [%q]\n[event.%s]\n", tc.event, tc.event)
		cfg, err := config.Parse([]byte(base + tc.options))
		if err != nil {
			t.Fatal(err)
		}
		targets, err := PlanTargets(cfg, t.TempDir())
		if err != nil || len(targets) != len(tc.want) {
			t.Fatalf("wanted keys %v, got %v, err=%v", tc.want, targets, err)
		}
		for i, key := range tc.want {
			if targets[i] != (Target{Event: tc.event, Key: key}) {
				t.Errorf("wanted %s/%s, got %+v", tc.event, key, targets[i])
			}
		}
	}
}

func TestGenerateUsesOnlyOverlayDirFiles(t *testing.T) {
	dir := t.TempDir()
	basePath := filepath.Join(dir, "base.png")
	avatarDir := filepath.Join(dir, "avatars")
	overlayDir := filepath.Join(dir, "overlays")

	writeSolidPNG(t, basePath, 64, 64, color.NRGBA{R: 20, G: 40, B: 80, A: 255})

	rainOverlay := image.NewNRGBA(image.Rect(0, 0, 32, 32))
	for y := range 16 {
		for x := range 16 {
			rainOverlay.SetNRGBA(x, y, color.NRGBA{R: 0, G: 255, B: 0, A: 255})
		}
	}
	rainOverlayPath := filepath.Join(overlayDir, "weather", "rain.png")
	saveTestPNG(t, rainOverlayPath, rainOverlay)

	cfg, err := config.Parse([]byte(`
timezone = "UTC"

[event]
priority = ["weather", "holiday", "date"]

[event.weather]
lat = 37.5665
lon = 126.9780
allowed = ["rain", "snow"]

[event.holiday]
country = "US"
allowed = ["christmas"]

[event.date]
allowed = ["12-25"]
`))
	if err != nil {
		t.Fatal(err)
	}

	dryResults, err := Generate(cfg, Options{
		BasePath:   basePath,
		AvatarDir:  avatarDir,
		OverlayDir: overlayDir,
		DryRun:     true,
	})
	if err != nil {
		t.Fatalf("dry run failed: %v", err)
	}
	if len(dryResults) != 4 {
		t.Fatalf("expected 4 targets, got %d: %+v", len(dryResults), dryResults)
	}
	if dryResults[0].Status != StatusPlanned || dryResults[0].OverlayPath != rainOverlayPath {
		t.Fatalf("expected weather/rain planned with overlay file, got %+v", dryResults[0])
	}
	if dryResults[1].Status != StatusSkippedNoOverlay || dryResults[2].Status != StatusSkippedNoOverlay || dryResults[3].Status != StatusSkippedNoOverlay {
		t.Fatalf("expected targets without overlay files to be skipped, got %+v", dryResults)
	}
	if _, err := os.Stat(filepath.Join(avatarDir, "weather", "rain.png")); !os.IsNotExist(err) {
		t.Fatal("dry run should not create output files")
	}

	results, err := Generate(cfg, Options{
		BasePath:   basePath,
		AvatarDir:  avatarDir,
		OverlayDir: overlayDir,
	})
	if err != nil {
		t.Fatalf("Generate failed: %v", err)
	}
	if results[0].Status != StatusGenerated || results[1].Status != StatusSkippedNoOverlay || results[2].Status != StatusSkippedNoOverlay || results[3].Status != StatusSkippedNoOverlay {
		t.Fatalf("unexpected generate statuses: %+v", results)
	}
	if _, err := os.Stat(filepath.Join(avatarDir, "weather", "snow.png")); !os.IsNotExist(err) {
		t.Fatal("weather/snow.png must not be generated without an overlay file")
	}
	if _, err := os.Stat(filepath.Join(avatarDir, "date", "12-25.png")); !os.IsNotExist(err) {
		t.Fatal("date/12-25.png must not be generated without an overlay file")
	}

	rainImg, err := decodeImage(filepath.Join(avatarDir, "weather", "rain.png"))
	if err != nil {
		t.Fatalf("failed to decode generated weather/rain.png: %v", err)
	}
	topLeft := color.NRGBAModel.Convert(rainImg.At(8, 8)).(color.NRGBA)
	if topLeft.G < 240 {
		t.Fatalf("expected green overlay on weather/rain.png top-left, got %+v", topLeft)
	}

	secondRun, err := Generate(cfg, Options{
		BasePath:   basePath,
		AvatarDir:  avatarDir,
		OverlayDir: overlayDir,
	})
	if err != nil {
		t.Fatalf("second run failed: %v", err)
	}
	if secondRun[0].Status != StatusSkippedExists {
		t.Fatalf("expected existing avatar to be skipped without force, got %+v", secondRun[0])
	}

	forcedRun, err := Generate(cfg, Options{
		BasePath:   basePath,
		AvatarDir:  avatarDir,
		OverlayDir: overlayDir,
		Force:      true,
	})
	if err != nil {
		t.Fatalf("forced run failed: %v", err)
	}
	if forcedRun[0].Status != StatusGenerated {
		t.Fatalf("expected existing avatar to be regenerated with force, got %+v", forcedRun[0])
	}
}

func TestGenerateSupportsAVIFAndGIFInputsToPNGOutput(t *testing.T) {
	dir := t.TempDir()
	basePath := filepath.Join(dir, "base.avif")
	avatarDir := filepath.Join(dir, "avatars")
	overlayDir := filepath.Join(dir, "overlays")

	baseImg := image.NewNRGBA(image.Rect(0, 0, 32, 32))
	for y := range 32 {
		for x := range 32 {
			baseImg.SetNRGBA(x, y, color.NRGBA{R: 20, G: 60, B: 180, A: 255})
		}
	}
	baseFile, err := os.Create(basePath)
	if err != nil {
		t.Fatal(err)
	}
	if err := avif.Encode(baseFile, baseImg); err != nil {
		_ = baseFile.Close()
		t.Fatal(err)
	}
	if err := baseFile.Close(); err != nil {
		t.Fatal(err)
	}

	gifOverlayPath := filepath.Join(overlayDir, "weather", "rain.gif")
	if err := os.MkdirAll(filepath.Dir(gifOverlayPath), 0o750); err != nil {
		t.Fatal(err)
	}
	palette := color.Palette{color.Transparent, color.RGBA{R: 0, G: 220, B: 0, A: 255}}
	gifOverlay := image.NewPaletted(image.Rect(0, 0, 32, 32), palette)
	for y := range 16 {
		for x := range 16 {
			gifOverlay.SetColorIndex(x, y, 1)
		}
	}
	gifFile, err := os.Create(gifOverlayPath)
	if err != nil {
		t.Fatal(err)
	}
	if err := gif.Encode(gifFile, gifOverlay, nil); err != nil {
		_ = gifFile.Close()
		t.Fatal(err)
	}
	if err := gifFile.Close(); err != nil {
		t.Fatal(err)
	}

	avifOverlayPath := filepath.Join(overlayDir, "weather", "snow.avif")
	avifOverlay := image.NewNRGBA(image.Rect(0, 0, 32, 32))
	for y := range 16 {
		for x := range 16 {
			avifOverlay.SetNRGBA(x, y, color.NRGBA{R: 240, G: 240, B: 240, A: 255})
		}
	}
	avifFile, err := os.Create(avifOverlayPath)
	if err != nil {
		t.Fatal(err)
	}
	if err := avif.Encode(avifFile, avifOverlay); err != nil {
		_ = avifFile.Close()
		t.Fatal(err)
	}
	if err := avifFile.Close(); err != nil {
		t.Fatal(err)
	}

	cfg, err := config.Parse([]byte(`
[event]
priority = ["weather"]
[event.weather]
lat = 37.5665
lon = 126.9780
allowed = ["rain", "snow"]
`))
	if err != nil {
		t.Fatal(err)
	}

	results, err := Generate(cfg, Options{
		BasePath:   basePath,
		AvatarDir:  avatarDir,
		OverlayDir: overlayDir,
	})
	if err != nil {
		t.Fatalf("Generate failed: %v", err)
	}
	if len(results) != 2 || results[0].Status != StatusGenerated || results[1].Status != StatusGenerated {
		t.Fatalf("expected both rain and snow generated, got %+v", results)
	}
	for _, item := range results {
		if filepath.Ext(item.OutputPath) != ".png" {
			t.Errorf("expected PNG output, got %q", item.OutputPath)
		}
		file, err := os.Open(item.OutputPath)
		if err != nil {
			t.Fatalf("failed to open output %q: %v", item.OutputPath, err)
		}
		_, format, err := image.Decode(file)
		_ = file.Close()
		if err != nil || format != "png" {
			t.Fatalf("expected valid PNG output for %q, got format=%q err=%v", item.OutputPath, format, err)
		}
	}
}
