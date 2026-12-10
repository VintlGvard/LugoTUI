package core

import (
	"fmt"
	"strconv"
	"strings"
)

const maxGridTracks = 128

type GridTrackKind uint8

const (
	GridAuto GridTrackKind = iota
	GridFixed
	GridPercent
	GridFraction
)

type GridTrack struct {
	Kind  GridTrackKind
	Value float64
}

func ParseGridTrack(v any) (GridTrack, bool) {
	if f, ok := FloatVal(v); ok {
		return GridTrack{Kind: GridFixed, Value: f}, Finite(f) && f >= 0 && f <= 1e6
	}
	s, ok := v.(string)
	if !ok || len(s) > 32 {
		return GridTrack{}, false
	}
	if s == "auto" {
		return GridTrack{}, true
	}
	if number, ok := strings.CutSuffix(s, "%"); ok {
		f, err := strconv.ParseFloat(number, 64)
		return GridTrack{Kind: GridPercent, Value: f / 100}, err == nil && Finite(f) && f >= 0 && f <= 100
	}
	if number, ok := strings.CutSuffix(s, "fr"); ok {
		f, err := strconv.ParseFloat(number, 64)
		return GridTrack{Kind: GridFraction, Value: f}, err == nil && Finite(f) && f > 0 && f <= 1e6
	}
	return GridTrack{}, false
}

func validateGridTracks(key string, value any, total *int) error {
	tracks, ok := value.([]any)
	if !ok || len(tracks) > maxGridTracks {
		return fmt.Errorf("%s must be an array of at most %d tracks", key, maxGridTracks)
	}
	for i, value := range tracks {
		if _, ok := ParseGridTrack(value); !ok {
			return fmt.Errorf("invalid %s track %d", key, i+1)
		}
		if s, ok := value.(string); ok && total != nil {
			*total += len(s)
		}
	}
	return nil
}
