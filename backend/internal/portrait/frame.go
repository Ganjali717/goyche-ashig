// Package portrait makes every portrait of the site look alike (Ganjali
// 27.12): one frame of 4:5 with the head in the same place and of about the
// same size, and initials where there is no picture.
package portrait

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"math"

	"github.com/Ganjali717/aze-saz/backend/internal/domain"
)

// Rect is a part of a picture in pixels.
type Rect struct{ X, Y, W, H int }

// Face is where a face was found: its middle in percent of the width and the
// height of the picture, its size in percent of the height.
type Face struct {
	X    float64 `json:"x"`
	Y    float64 `json:"y"`
	Size float64 `json:"size"`
}

// Widths of the files for visitors; the height is 5/4 of it.
var Widths = []int{320, 640, 960}

const (
	faceShare = 0.30 // of the height of the frame, from the brows to the chin: a papaq has room above
	eyeLine   = 0.45 // where the middle of the face stands in the frame
	restingY  = 35.0 // percent: where a face mostly is when none was found
	closest   = 240  // px: a narrower frame would be a blur at the size of a card
)

// Frame is the 4:5 part of a w×h picture. The editor's marked part gives the
// scale and the focus the place; without them the face does, and without a
// face it is the largest frame there is. It never leaves the picture and
// never goes closer than `closest`. The CMS shows the same frame
// before saving (frontend/src/lib/portraitFrame.ts); portraitFrame.cases.json
// is the test of both.
func Frame(w, h int, focus *domain.Point, crop *domain.Crop, face *Face) Rect {
	fw, fh := float64(w), float64(h)
	most := math.Min(fw, fh*4/5)
	least := math.Min(most, closest)
	if focus != nil && face != nil && math.Hypot((focus.X-face.X)*fw/100, (focus.Y-face.Y)*fh/100) > face.Size*fh/100 {
		face = nil // the editor points at somebody else
	}
	width, line := most, eyeLine
	at := domain.Point{X: 50, Y: restingY}
	switch {
	case crop != nil:
		width, line = math.Max(crop.W*fw/100, crop.H*fh/100*4/5), 0.5
		at = domain.Point{X: crop.X + crop.W/2, Y: crop.Y + crop.H/2}
	case face != nil:
		width = face.Size * fh / 100 / faceShare * 4 / 5
		at = domain.Point{X: face.X, Y: face.Y}
	}
	if focus != nil {
		at = *focus
	}
	width = math.Min(most, math.Max(least, width))
	height := width * 5 / 4
	x := math.Max(0, math.Min(fw-width, at.X*fw/100-width/2))
	y := math.Max(0, math.Min(fh-height, at.Y*fh/100-height*line))
	// Half up, as Math.round in the browser.
	round := func(v float64) int { return int(math.Floor(v + 0.5)) }
	r := Rect{X: round(x), Y: round(y), W: round(width), H: round(height)}
	r.W, r.H = min(r.W, w), min(r.H, h)
	r.X, r.Y = min(r.X, w-r.W), min(r.Y, h-r.H)
	return r
}

// version of the frame and of the files: a change makes every portrait anew.
const version = "1"

// Tag names the frame an editor has chosen: another choice, another tag, so
// the files of two choices never mix and may be cached for good.
func Tag(focus *domain.Point, crop *domain.Crop) string {
	b, _ := json.Marshal([]any{version, focus, crop})
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:4])
}
