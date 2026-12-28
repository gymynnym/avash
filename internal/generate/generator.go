package generate

import (
	"errors"
	"fmt"
	"image"
	"image/draw"
	_ "image/gif"
	_ "image/jpeg"
	"image/png"
	"os"
	"path/filepath"

	_ "github.com/gen2brain/avif"
	xdraw "golang.org/x/image/draw"
	_ "golang.org/x/image/webp"

	"github.com/gymynnym/avash/internal/avatar"
	"github.com/gymynnym/avash/internal/config"
)

type ItemStatus string

const (
	StatusGenerated        ItemStatus = "generated"
	StatusPlanned          ItemStatus = "planned"
	StatusSkippedExists    ItemStatus = "skipped_exists"
	StatusSkippedNoOverlay ItemStatus = "skipped_no_overlay"
)

type Target struct {
	Event string
	Key   string
}

type Options struct {
	BasePath   string
	AvatarDir  string
	OverlayDir string
	Force      bool
	DryRun     bool
}

type ItemResult struct {
	Event       string
	Key         string
	OutputPath  string
	OverlayPath string
	Status      ItemStatus
}

func PlanTargets(cfg *config.Config, overlayDir string) ([]Target, error) {
	seen := make(map[Target]bool)
	var targets []Target
	appendKeys := func(eventName string, keys []string) {
		for _, key := range keys {
			target := Target{Event: eventName, Key: key}
			if seen[target] {
				continue
			}
			seen[target] = true
			targets = append(targets, target)
		}
	}

	for _, eventName := range cfg.Event.Priority {
		if !cfg.IsEventEnabled(eventName) {
			continue
		}
		switch eventName {
		case config.EventWeather:
			appendKeys(eventName, allowedOrDefault(cfg.Event.Weather.Allowed, config.ValidWeathers))
		case config.EventHoliday:
			keys := cfg.Event.Holiday.Allowed
			if len(keys) == 0 {
				var err error
				keys, err = discoverOverlayKeys(overlayDir, eventName)
				if err != nil {
					return nil, err
				}
			}
			appendKeys(eventName, keys)
		case config.EventWeekday:
			appendKeys(eventName, allowedOrDefault(cfg.Event.Weekday.Allowed, config.ValidWeekdays))
		case config.EventMonth:
			appendKeys(eventName, allowedOrDefault(cfg.Event.Month.Allowed, config.ValidMonths))
		case config.EventLeapDay:
			appendKeys(eventName, allowedOrDefault(cfg.Event.LeapDay.Allowed, config.ValidLeapDayKeys))
		case config.EventDate:
			appendKeys(eventName, cfg.Event.Date.Allowed)
		case config.EventSeason:
			appendKeys(eventName, allowedOrDefault(cfg.Event.Season.Allowed, config.ValidSeasons))
		case config.EventMoonPhase:
			appendKeys(eventName, allowedOrDefault(cfg.Event.MoonPhase.Allowed, config.ValidMoonPhases))
		case config.EventRandom:
			keys := cfg.Event.Random.Allowed
			if len(keys) == 0 {
				var err error
				keys, err = discoverOverlayKeys(overlayDir, eventName)
				if err != nil {
					return nil, err
				}
			}
			appendKeys(eventName, keys)
		}
	}

	return targets, nil
}

func allowedOrDefault(allowed, defaults []string) []string {
	if len(allowed) > 0 {
		return allowed
	}
	return defaults
}

func Generate(cfg *config.Config, opts Options) ([]ItemResult, error) {
	if opts.BasePath == "" {
		return nil, errors.New("base avatar path is required")
	}
	if opts.OverlayDir == "" {
		return nil, errors.New("overlay directory path is required")
	}

	baseImg, err := decodeImage(opts.BasePath)
	if err != nil {
		return nil, fmt.Errorf("failed to load base avatar %q: %w", opts.BasePath, err)
	}
	bounds := baseImg.Bounds()
	if bounds.Dx() <= 0 || bounds.Dy() <= 0 {
		return nil, fmt.Errorf("base avatar %q has invalid dimensions %dx%d", opts.BasePath, bounds.Dx(), bounds.Dy())
	}

	targets, err := PlanTargets(cfg, opts.OverlayDir)
	if err != nil {
		return nil, err
	}

	results := make([]ItemResult, 0, len(targets))
	for _, target := range targets {
		outPath := filepath.Join(opts.AvatarDir, target.Event, target.Key+".png")
		item := ItemResult{
			Event:      target.Event,
			Key:        target.Key,
			OutputPath: outPath,
		}

		if !opts.Force {
			existingPath, found, err := avatar.Resolve(opts.AvatarDir, target.Event, target.Key)
			if err != nil {
				return nil, err
			}
			if found {
				item.OutputPath = existingPath
				item.Status = StatusSkippedExists
				results = append(results, item)
				continue
			}
		}

		overlayPath, found, err := avatar.Resolve(opts.OverlayDir, target.Event, target.Key)
		if err != nil {
			return nil, err
		}
		if !found {
			item.Status = StatusSkippedNoOverlay
			results = append(results, item)
			continue
		}
		item.OverlayPath = overlayPath

		if opts.DryRun {
			item.Status = StatusPlanned
			results = append(results, item)
			continue
		}

		overlayImg, err := decodeImage(overlayPath)
		if err != nil {
			return nil, fmt.Errorf("failed to load overlay %q: %w", overlayPath, err)
		}

		composed := Composite(baseImg, overlayImg)
		if err := writePNG(outPath, composed); err != nil {
			return nil, err
		}

		item.Status = StatusGenerated
		results = append(results, item)
	}

	return results, nil
}

func Composite(baseImg, overlayImg image.Image) *image.NRGBA {
	baseBounds := baseImg.Bounds()
	dstRect := image.Rect(0, 0, baseBounds.Dx(), baseBounds.Dy())
	canvas := image.NewNRGBA(dstRect)
	draw.Draw(canvas, dstRect, baseImg, baseBounds.Min, draw.Src)

	if overlayImg == nil {
		return canvas
	}

	overlayBounds := overlayImg.Bounds()
	layer := overlayImg
	if overlayBounds.Dx() != dstRect.Dx() || overlayBounds.Dy() != dstRect.Dy() {
		scaled := image.NewNRGBA(dstRect)
		xdraw.CatmullRom.Scale(scaled, dstRect, overlayImg, overlayBounds, xdraw.Over, nil)
		layer = scaled
	}
	draw.Draw(canvas, dstRect, layer, layer.Bounds().Min, draw.Over)
	return canvas
}

func discoverOverlayKeys(overlayDir, eventName string) ([]string, error) {
	if overlayDir == "" {
		return nil, nil
	}
	return avatar.ListKeys(overlayDir, eventName)
}

func decodeImage(path string) (image.Image, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer func() { _ = file.Close() }()

	img, _, err := image.Decode(file)
	if err != nil {
		return nil, err
	}
	return img, nil
}

func writePNG(path string, img image.Image) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		return fmt.Errorf("failed to create output directory for %q: %w", path, err)
	}
	file, err := os.Create(path)
	if err != nil {
		return fmt.Errorf("failed to create output avatar %q: %w", path, err)
	}
	encodeErr := png.Encode(file, img)
	closeErr := file.Close()
	if encodeErr != nil {
		return fmt.Errorf("failed to encode PNG %q: %w", path, encodeErr)
	}
	if closeErr != nil {
		return fmt.Errorf("failed to close output avatar %q: %w", path, closeErr)
	}
	return nil
}
