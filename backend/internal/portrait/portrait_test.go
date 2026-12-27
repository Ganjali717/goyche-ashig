package portrait_test

import (
	"encoding/json"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Ganjali717/aze-saz/backend/internal/domain"
	"github.com/Ganjali717/aze-saz/backend/internal/portrait"
)

func cases(t *testing.T, name string, to any) {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("../../../frontend/src/lib", name))
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(b, to); err != nil {
		t.Fatal(err)
	}
}

func TestInitials(t *testing.T) {
	var list [][2]string
	cases(t, "initials.cases.json", &list)
	for _, c := range list {
		if got := portrait.Initials(c[0]); got != c[1] {
			t.Errorf("Initials(%q) = %q, want %q", c[0], got, c[1])
		}
	}
}

func TestFrame(t *testing.T) {
	var list []struct {
		Name  string
		W, H  int
		Focus *domain.Point
		Crop  *domain.Crop
		Face  *portrait.Face
		Rect  [4]int
	}
	cases(t, "portraitFrame.cases.json", &list)
	for _, c := range list {
		r := portrait.Frame(c.W, c.H, c.Focus, c.Crop, c.Face)
		if got := [4]int{r.X, r.Y, r.W, r.H}; got != c.Rect {
			t.Errorf("%s: %v, want %v", c.Name, got, c.Rect)
		}
	}
}

// Whatever the picture and the choice, the frame is 4:5 and inside.
func TestFrameHolds(t *testing.T) {
	for _, w := range []int{1, 7, 189, 640, 4000} {
		for _, h := range []int{1, 9, 252, 641, 4000} {
			for _, at := range []float64{0, 33.3, 100} {
				for _, size := range []float64{0, 1, 30, 100} {
					r := portrait.Frame(w, h, &domain.Point{X: at, Y: 100 - at}, nil, &portrait.Face{X: at, Y: 100 - at, Size: size})
					if r.X < 0 || r.Y < 0 || r.X+r.W > w || r.Y+r.H > h {
						t.Fatalf("%dx%d at %v: %+v leaves the picture", w, h, at, r)
					}
					if min(w, h) > 100 && math.Abs(float64(r.W)*5/4-float64(r.H)) > 1.5 {
						t.Fatalf("%dx%d: %+v is not 4:5", w, h, r)
					}
				}
			}
		}
	}
}

func TestTag(t *testing.T) {
	seen := map[string]bool{}
	for _, tag := range []string{
		portrait.Tag(nil, nil), portrait.Tag(&domain.Point{X: 1, Y: 2}, nil), portrait.Tag(&domain.Point{X: 2, Y: 1}, nil),
		portrait.Tag(nil, &domain.Crop{X: 1, Y: 2, W: 50, H: 50}),
	} {
		if len(tag) != 8 || seen[tag] {
			t.Errorf("tag %q", tag)
		}
		seen[tag] = true
	}
}

func gray(w, h int, f func(x, y int) uint8) portrait.Gray {
	g := portrait.Gray{W: w, H: h, Pix: make([]uint8, w*h)}
	for i := range g.Pix {
		g.Pix[i] = f(i%w, i/w)
	}
	return g
}

func TestLight(t *testing.T) {
	all := portrait.Rect{W: 256, H: 10}
	if g, c := portrait.Light(gray(256, 10, func(x, _ int) uint8 { return uint8(x) }), all); g != 1 || c != 1 {
		t.Errorf("a good picture is left alone, got %v %v", g, c)
	}
	if g, c := portrait.Light(gray(256, 10, func(x, _ int) uint8 { return uint8(x / 2) }), all); g <= 1 || g > 1.35 || c != 1 {
		t.Errorf("dark: %v %v", g, c)
	}
	if g, c := portrait.Light(gray(256, 10, func(x, _ int) uint8 { return uint8(110 + x/4) }), all); g != 1 || c <= 1 || c > 1.25 {
		t.Errorf("faded: %v %v", g, c)
	}
	if g, c := portrait.Light(gray(4, 4, func(int, int) uint8 { return 0 }), portrait.Rect{X: 9, Y: 9, W: 1, H: 1}); g != 1 || c != 1 {
		t.Errorf("outside: %v %v", g, c)
	}
}

func TestFindFace(t *testing.T) {
	if f, err := portrait.FindFace(gray(300, 400, func(x, y int) uint8 { return uint8(x*7 ^ y*3) })); err != nil || f != nil {
		t.Errorf("a pattern is no face: %+v %v", f, err)
	}
	// The sample of the detector itself, so that no face lies in this repository.
	dir, err := exec.Command("go", "list", "-m", "-f", "{{.Dir}}", "github.com/esimov/pigo").Output()
	if err != nil {
		t.Fatal(err)
	}
	in := filepath.Join(strings.TrimSpace(string(dir)), "testdata", "sample.jpg")
	pgm, err := exec.Command("ffmpeg", "-loglevel", "error", "-i", in, "-vf", "format=gray", "-f", "image2pipe", "-c:v", "pgm", "-").Output() // #nosec G204 -- a file of a module
	if err != nil {
		t.Skip("ffmpeg is not here:", err)
	}
	g, err := portrait.ReadPGM(pgm)
	if err != nil {
		t.Fatal(err)
	}
	f, err := portrait.FindFace(g)
	if err != nil || f == nil {
		t.Fatalf("face: %+v %v", f, err)
	}
	if math.Abs(f.X-50) > 6 || math.Abs(f.Y-50) > 12 || f.Size < 35 || f.Size > 75 {
		t.Errorf("face at %+v", f)
	}
}

func TestReadPGM(t *testing.T) {
	for _, bad := range []string{"", "P6\n1 1\n255\nx", "P5\n2 2\n255\nabc", "P5\n99999 1\n255\n", "P5\n1 1\n65535\nab"} {
		if _, err := portrait.ReadPGM([]byte(bad)); err == nil {
			t.Errorf("%q read", bad)
		}
	}
}
