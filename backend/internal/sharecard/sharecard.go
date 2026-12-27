// Package sharecard draws the picture a messenger shows with the link to an
// ashiq (Ganjali 27.12): 1200×630, the portrait or the placeholder of the
// site on the left, the name on the right.
package sharecard

import (
	"bytes"
	_ "embed" // the ground and the face of the letters
	"image"
	"image/color"
	"image/draw"
	"image/jpeg"
	"image/png"
	"strings"
	"sync"

	xdraw "golang.org/x/image/draw"
	"golang.org/x/image/font"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/fixed"
)

// Width and Height of the picture; the portrait takes the first 504 px, 4:5.
const (
	Width, Height = 1200, 630
	portraitWidth = 504
	left          = portraitWidth + 72
	room          = Width - left - 60
)

var (
	//go:embed assets/ground.png
	groundPNG []byte
	//go:embed assets/serif.ttf
	serifTTF []byte

	ink   = color.RGBA{0x1b, 0x19, 0x16, 0xff}
	white = color.RGBA{0xff, 0xff, 0xff, 0xff}
	gold  = color.RGBA{0xd9, 0xb3, 0x6a, 0xff}
)

var assets = sync.OnceValues(func() (a struct {
	ground image.Image
	serif  *opentype.Font
}, err error) {
	if a.ground, err = png.Decode(bytes.NewReader(groundPNG)); err != nil {
		return a, err
	}
	a.serif, err = opentype.Parse(serifTTF)
	return a, err
})

// Card is what the picture says.
type Card struct {
	Name, Line, Brand string
	Initials          string
	Photo             image.Image // the 4:5 portrait; nil = the placeholder
}

// JPEG draws the card.
func (c Card) JPEG() ([]byte, error) {
	a, err := assets()
	if err != nil {
		return nil, err
	}
	img := image.NewRGBA(image.Rect(0, 0, Width, Height))
	draw.Draw(img, img.Bounds(), a.ground, image.Point{}, draw.Src)
	face := func(size float64) (font.Face, error) {
		return opentype.NewFace(a.serif, &opentype.FaceOptions{Size: size, DPI: 72, Hinting: font.HintingNone})
	}
	text := func(s string, size float64, x, y int, col color.Color) error {
		f, err := face(size)
		if err != nil {
			return err
		}
		defer func() { _ = f.Close() }()
		(&font.Drawer{Dst: img, Src: image.NewUniform(col), Face: f, Dot: fixed.P(x, y)}).DrawString(s)
		return nil
	}
	if c.Photo != nil {
		xdraw.CatmullRom.Scale(img, image.Rect(0, 0, portraitWidth, Height), c.Photo, c.Photo.Bounds(), draw.Src, nil)
	} else if err := text(c.Initials, 106, 35, 118, ink); err != nil {
		return nil, err
	}
	size, lines := 88.0, []string{c.Name}
	for ; size >= 40; size -= 6 {
		f, err := face(size)
		if err != nil {
			return nil, err
		}
		lines = wrap(f, c.Name, room)
		wide := 0
		for _, l := range lines {
			wide = max(wide, font.MeasureString(f, l).Ceil())
		}
		_ = f.Close()
		if len(lines) <= 3 && wide <= room {
			break
		}
	}
	lines = lines[:min(3, len(lines))]
	for i, l := range lines {
		if err := text(l, size, left, 360-int(size)*(len(lines)-1-i), white); err != nil {
			return nil, err
		}
	}
	if err := text(c.Line, 34, left, 452, white); err != nil {
		return nil, err
	}
	if err := text(c.Brand, 34, left, 96, gold); err != nil {
		return nil, err
	}
	var b bytes.Buffer
	err = jpeg.Encode(&b, img, &jpeg.Options{Quality: 86})
	return b.Bytes(), err
}

// wrap breaks a name between its words.
func wrap(f font.Face, s string, width int) []string {
	var out []string
	line := ""
	for _, w := range strings.Fields(s) {
		next := strings.TrimSpace(line + " " + w)
		if line != "" && font.MeasureString(f, next).Ceil() > width {
			out = append(out, line)
			next = w
		}
		line = next
	}
	return append(out, line)
}
