package portrait

import (
	"bufio"
	"bytes"
	_ "embed" // the detector's cascade
	"errors"
	"fmt"
	"io"
	"math"
	"sync"

	pigo "github.com/esimov/pigo/core"
)

// The cascade of pigo (MIT, data/facefinder.LICENSE): it only says where a
// face is, on this server, and knows nothing about whose it is.
//
//go:embed data/facefinder
var cascade []byte

var finder = sync.OnceValues(func() (*pigo.Pigo, error) { return pigo.NewPigo().Unpack(cascade) })

// Gray is a picture in shades of gray.
type Gray struct {
	W, H int
	Pix  []uint8
}

// ReadPGM reads what ffmpeg writes as «pgm» (8 bits).
func ReadPGM(b []byte) (Gray, error) {
	r := bufio.NewReader(bytes.NewReader(b))
	var magic string
	var w, h, top int
	if _, err := fmt.Fscan(r, &magic, &w, &h, &top); err != nil || magic != "P5" || top != 255 || w <= 0 || h <= 0 || w > 1<<14 || h > 1<<14 {
		return Gray{}, errors.New("portrait: not an 8-bit pgm")
	}
	_, _ = r.ReadByte()
	g := Gray{W: w, H: h, Pix: make([]uint8, w*h)}
	_, err := io.ReadFull(r, g.Pix)
	return g, err
}

// sure is the score under which a found face is more often a pattern.
const sure = 10

// FindFace returns the face the portrait is about: the clearest of the large
// ones. nil means that none was found.
func FindFace(g Gray) (*Face, error) {
	p, err := finder()
	if err != nil {
		return nil, err
	}
	small := min(g.W, g.H)
	dets := p.RunCascade(pigo.CascadeParams{
		MinSize: max(20, small/12), MaxSize: small, ShiftFactor: 0.08, ScaleFactor: 1.08,
		ImageParams: pigo.ImageParams{Pixels: g.Pix, Rows: g.H, Cols: g.W, Dim: g.W},
	}, 0)
	var best *pigo.Detection
	weight := func(d pigo.Detection) float64 { return float64(d.Q) * math.Sqrt(float64(d.Scale)) }
	for _, d := range p.ClusterDetections(dets, 0.2) {
		if d.Q >= sure && (best == nil || weight(d) > weight(*best)) {
			best = &d
		}
	}
	if best == nil {
		return nil, nil
	}
	pct := func(v, of int) float64 { return math.Round(float64(v)/float64(of)*1000) / 10 }
	return &Face{X: pct(best.Col, g.W), Y: pct(best.Row, g.H), Size: pct(best.Scale, g.H)}, nil
}

// Light says how to even out a picture that is clearly too dark or faded:
// gamma and contrast of the brightness alone, 1 and 1 for all others. The
// colours, the grain and the features stay as they are.
func Light(g Gray, part Rect) (gamma, contrast float64) {
	var hist [256]int
	n, sum := 0, 0
	for y := max(0, part.Y); y < min(g.H, part.Y+part.H); y++ {
		for _, v := range g.Pix[y*g.W+max(0, part.X) : y*g.W+min(g.W, part.X+part.W)] {
			hist[v]++
			sum += int(v)
			n++
		}
	}
	if n == 0 {
		return 1, 1
	}
	level := func(share float64) int {
		seen := 0
		for v, c := range hist {
			if seen += c; float64(seen) >= share*float64(n) {
				return v
			}
		}
		return 255
	}
	gamma, contrast = 1, 1
	if mean := float64(sum) / float64(n); mean < 70 {
		// Up to the middle grey of the other portraits, at most a third.
		gamma = math.Min(1.35, math.Log(math.Max(mean, 1)/255)/math.Log(95.0/255))
	}
	if spread := level(0.95) - level(0.05); spread < 110 {
		contrast = math.Min(1.25, 110/math.Max(float64(spread), 1))
	}
	return math.Round(gamma*100) / 100, math.Round(contrast*100) / 100
}
