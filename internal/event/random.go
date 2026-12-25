package event

import (
	"crypto/rand"
	"math/big"
	"time"

	"github.com/gymynnym/avash/internal/avatar"
	"github.com/gymynnym/avash/internal/config"
)

type RandomEvent struct {
	Allowed  []string
	RandIntn func(n int) (int, error)
}

func (e *RandomEvent) Name() string {
	return config.EventRandom
}

func (e *RandomEvent) Match(_ time.Time, avatarDir string) (MatchResult, bool, error) {
	keys := e.Allowed
	if len(keys) == 0 {
		discovered, err := avatar.ListKeys(avatarDir, e.Name())
		if err != nil {
			return MatchResult{}, false, err
		}
		keys = discovered
	}

	type candidate struct {
		key  string
		path string
	}
	var candidates []candidate
	for _, key := range keys {
		path, found, err := avatar.Resolve(avatarDir, e.Name(), key)
		if err != nil {
			return MatchResult{}, false, err
		}
		if found {
			candidates = append(candidates, candidate{key: key, path: path})
		}
	}
	if len(candidates) == 0 {
		return MatchResult{}, false, nil
	}

	idx, err := e.pickIndex(len(candidates))
	if err != nil {
		return MatchResult{}, false, err
	}
	chosen := candidates[idx]
	return MatchResult{
		Event:     e.Name(),
		Key:       chosen.key,
		ImagePath: chosen.path,
	}, true, nil
}

func (e *RandomEvent) pickIndex(n int) (int, error) {
	if n <= 1 {
		return 0, nil
	}
	if e.RandIntn != nil {
		return e.RandIntn(n)
	}
	num, err := rand.Int(rand.Reader, big.NewInt(int64(n)))
	if err != nil {
		return 0, err
	}
	return int(num.Int64()), nil
}
