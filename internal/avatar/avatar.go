package avatar

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

var SupportedExtensions = []string{".png", ".jpg", ".jpeg", ".webp", ".avif", ".gif"}

type Image struct {
	Event string
	Key   string
	Path  string
	Data  []byte
	Hash  string
	Tag   string
}

func Resolve(avatarDir, eventName, key string) (string, bool, error) {
	if strings.ContainsAny(key, `/\`) || strings.Contains(key, "..") || key == "" {
		return "", false, fmt.Errorf("invalid avatar key %q", key)
	}
	dir := filepath.Join(avatarDir, eventName)
	for _, ext := range SupportedExtensions {
		candidate := filepath.Join(dir, key+ext)
		info, err := os.Stat(candidate)
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil {
			return "", false, fmt.Errorf("failed to inspect avatar file %q: %w", candidate, err)
		}
		if info.Mode().IsRegular() {
			return candidate, true, nil
		}
	}
	return "", false, nil
}

func ListKeys(avatarDir, eventName string) ([]string, error) {
	dir := filepath.Join(avatarDir, eventName)
	entries, err := os.ReadDir(dir)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("failed to read avatar directory %q: %w", dir, err)
	}
	seen := make(map[string]bool)
	var keys []string
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		name := entry.Name()
		ext := strings.ToLower(filepath.Ext(name))
		if !slices.Contains(SupportedExtensions, ext) {
			continue
		}
		key := strings.TrimSuffix(name, filepath.Ext(name))
		if key == "" || seen[key] {
			continue
		}
		seen[key] = true
		keys = append(keys, key)
	}
	slices.Sort(keys)
	return keys, nil
}

func Load(path, eventName, key string) (*Image, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read avatar image %q: %w", path, err)
	}
	if len(data) == 0 {
		return nil, fmt.Errorf("avatar image %q is empty", path)
	}
	sum := sha256.Sum256(data)
	hash := hex.EncodeToString(sum[:])
	return &Image{
		Event: eventName,
		Key:   key,
		Path:  path,
		Data:  data,
		Hash:  hash,
		Tag:   FormatTag(eventName, key, hash),
	}, nil
}

func FormatTag(eventName, key, hash string) string {
	shortHash := hash
	if len(shortHash) > 12 {
		shortHash = shortHash[:12]
	}
	return fmt.Sprintf("avash:%s/%s:%s", eventName, key, shortHash)
}
