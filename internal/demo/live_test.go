package demo

import (
	"errors"
	"testing"

	"github.com/Padomart/osmo-sync/pkg/osmo"
	"github.com/Padomart/osmo-sync/pkg/osmo/video"
)

func keyframe(au []byte) bool {
	for _, n := range nals(au) {
		if n[0]&0x1f == 5 {
			return true
		}
	}
	return false
}

func TestClip(t *testing.T) {
	aus := clip()
	if len(aus) != 3*clipGOP {
		t.Fatalf("%d frames in the clip", len(aus))
	}
	for i, au := range aus {
		if keyframe(au) != (i%clipGOP == 0) {
			t.Errorf("frame %d: keyframe %v", i, keyframe(au))
		}
		for _, n := range nals(au) {
			if typ := n[0] & 0x1f; typ == 6 || typ == 9 {
				t.Errorf("frame %d holds a NAL of type %d", i, typ)
			}
		}
	}
}

// The swapped frames follow the camera's keyframes and decode where the
// system has a decoder.
func TestFramesDecode(t *testing.T) {
	var s Frames
	dec, err := video.NewDecoder()
	if errors.Is(err, video.ErrNoDecoder) {
		dec = nil
	} else if err != nil {
		t.Fatal(err)
	}
	if dec != nil {
		defer dec.Close()
	}
	pics := 0
	for i := range 100 {
		f := s.Frame(osmo.Frame{Keyframe: i%clipGOP == 0, Width: 1280, Height: 720, Seq: uint64(i + 1)})
		if keyframe(f.AU) != f.Keyframe {
			t.Fatalf("frame %d: keyframe %v for a camera keyframe %v", i, keyframe(f.AU), f.Keyframe)
		}
		if dec == nil {
			continue
		}
		pic, ok, err := dec.Decode(f)
		if err != nil {
			t.Fatalf("frame %d: %v", i, err)
		}
		if ok {
			pics++
			if pic.Width != 1280 || pic.Height != 720 || pic.Format != video.NV12 {
				t.Fatalf("frame %d: %dx%d format %d", i, pic.Width, pic.Height, pic.Format)
			}
		}
	}
	if dec != nil && pics != 100 {
		t.Errorf("%d pictures of 100 frames", pics)
	}
}
