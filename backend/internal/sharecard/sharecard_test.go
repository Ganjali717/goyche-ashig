package sharecard_test

import (
	"bytes"
	"image"
	"image/color"
	"image/draw"
	"image/jpeg"
	"os"
	"testing"

	"github.com/Ganjali717/aze-saz/backend/internal/sharecard"
)

func TestCard(t *testing.T) {
	photo := image.NewRGBA(image.Rect(0, 0, 64, 80))
	draw.Draw(photo, photo.Bounds(), image.NewUniform(color.RGBA{200, 20, 20, 255}), image.Point{}, draw.Src)
	red := func(img image.Image) bool { r, g, _, _ := img.At(250, 300).RGBA(); return r > 40000 && g < 15000 }
	for name, c := range map[string]sharecard.Card{
		"placeholder": {Name: "Aşıq Ələsgər", Line: "XIX–XX əsr · Ağkilsə", Brand: "Göyçə Aşıq Məktəbi", Initials: "Ə"},
		"photo":       {Name: "Aşıq Məhəmməd Rzayev", Brand: "Göyçə Aşıq Məktəbi", Photo: photo},
		"long":        {Name: "Çoxuzunadlıbirsənətkarınadısığmayacaqqədəruzun Göyçəli Ağkilsəli Daşkəndli Yarpızlı", Initials: "ÇG"},
		"empty":       {},
	} {
		b, err := c.JPEG()
		if err != nil {
			t.Fatal(name, err)
		}
		if dir := os.Getenv("CARDS_DIR"); dir != "" {
			_ = os.WriteFile(dir+"/card-"+name+".jpg", b, 0o600)
		}
		img, err := jpeg.Decode(bytes.NewReader(b))
		if err != nil || img.Bounds().Dx() != 1200 || img.Bounds().Dy() != 630 {
			t.Fatalf("%s: %v %v", name, img.Bounds(), err)
		}
		if red(img) != (c.Photo != nil) {
			t.Errorf("%s: the photo is in the wrong place", name)
		}
		if len(b) > 300<<10 {
			t.Errorf("%s: %d KB", name, len(b)>>10)
		}
	}
}
