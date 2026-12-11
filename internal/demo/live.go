package demo

import (
	"bytes"
	_ "embed"
	"sync"

	"github.com/Padomart/osmo-sync/pkg/osmo"
)

// The simulated camera's preview frames carry no picture (osmotest sends stub
// slices that no decoder takes), so in demo mode the app swaps each frame's
// access unit for one of a short synthetic clip, keyframe for keyframe: the
// platform's decoder then decodes real H.264 at the A5P's size and rate.
//
// live.h264 is 3 s of FFmpeg's "gradients" pattern (no camera footage), in the
// form of the camera's preview (docs/PROTOCOL.md §4.10 of osmo-sync):
//
//	ffmpeg -f lavfi -i "gradients=s=1280x720:r=30:d=3:speed=0.015:n=3:seed=11:c0=0x26465a:c1=0x8fb3c4:c2=0xd8c49c:type=linear,format=yuv420p" \
//	  -c:v libx264 -profile:v high -level 3.2 -pix_fmt yuv420p -bf 0 -g 30 -keyint_min 30 -sc_threshold 0 -crf 30 \
//	  -x264-params aud=1:sliced-threads=0:threads=1 -f h264 live.h264
//
//go:embed live.h264
var clipData []byte

// clipGOP is the clip's keyframe interval, which the demo camera sends at too.
const clipGOP = 30

var (
	clipOnce sync.Once
	clipAUs  [][]byte
)

// clip splits live.h264 into access units at its delimiters, without the
// delimiters and SEI (as osmo.Frame.AU holds them), with 4-byte start codes.
func clip() [][]byte {
	clipOnce.Do(func() {
		var au []byte
		flush := func() {
			if len(au) > 0 {
				clipAUs = append(clipAUs, au)
			}
			au = nil
		}
		for _, n := range nals(clipData) {
			switch n[0] & 0x1f {
			case 9: // access-unit delimiter: a new frame
				flush()
			case 6: // SEI
			default:
				au = append(append(au, 0, 0, 0, 1), n...)
			}
		}
		flush()
	})
	return clipAUs
}

// nals splits an Annex B stream at its start codes.
func nals(b []byte) [][]byte {
	var out [][]byte
	start := -1
	for i := 0; i+2 < len(b); {
		if b[i] == 0 && b[i+1] == 0 && b[i+2] == 1 {
			if start >= 0 {
				out = append(out, bytes.TrimRight(b[start:i], "\x00"))
			}
			i += 3
			start = i
			continue
		}
		i++
	}
	if start >= 0 && start < len(b) {
		out = append(out, b[start:])
	}
	return out
}

// Frames swaps the simulated camera's preview frames for the clip's. Frames
// must be fed in order, as one live view delivers them.
type Frames struct {
	mu  sync.Mutex
	gop int // the clip's keyframe interval being played
	at  int // the clip's frame shown last
}

// Frame returns f with the clip's next access unit: a keyframe starts the
// clip's next second, a P-frame follows the one before it.
func (s *Frames) Frame(f osmo.Frame) osmo.Frame {
	aus := clip()
	if len(aus) < clipGOP {
		return f
	}
	gops := len(aus) / clipGOP
	s.mu.Lock()
	defer s.mu.Unlock()
	if f.Keyframe {
		s.gop = (s.gop + 1) % gops
		s.at = s.gop * clipGOP
	} else if s.at+1 < (s.gop+1)*clipGOP {
		s.at++
	}
	f.AU = aus[s.at]
	return f
}
