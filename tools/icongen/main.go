// Command icongen draws Offshoot's icons: a camera lens with a shoot growing
// off it. It writes the app icon (assets/icon.png, which mygo build turns into
// the .icns, the Windows icon resource and the Linux desktop icon), the window
// icon, and the tray icon, a black-and-transparent template.
//
//	go run ./tools/icongen
package main

import (
	"bytes"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"log"
	"math"
	"os"
	"path/filepath"

	"golang.org/x/image/vector"
)

func main() {
	write("assets/icon.png", appIcon(1024))
	write("internal/app/icons/window.png", appIcon(256))
	write("internal/app/icons/tray.png", trayIcon(32))
	write("internal/app/icons/tray-rec.png", trayRecIcon(32))
}

func write(path string, img image.Image) {
	var b bytes.Buffer
	if err := png.Encode(&b, img); err != nil {
		log.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		log.Fatal(err)
	}
	if err := os.WriteFile(path, b.Bytes(), 0o644); err != nil {
		log.Fatal(err)
	}
}

// The design, on a 100×100 grid.
var (
	lensC  = pt{50, 61} // the lens: a ring, glass inside
	lensR  = 24.0
	ringW  = 7.0
	stem   = [4]pt{{50, 36}, {50, 31}, {50.5, 27}, {51, 23}} // the shoot, straight up from the ring
	stemW  = 4.5
	leaf1  = leaf{base: pt{51, 24}, tip: pt{35, 16}, width: 6.5}
	leaf2  = leaf{base: pt{51, 24}, tip: pt{68, 13}, width: 6.5}
	bg0    = color.NRGBA{0x1d, 0x2b, 0x3a, 0xff} // slate, top
	bg1    = color.NRGBA{0x0b, 0x12, 0x1c, 0xff} // bottom
	ring   = color.NRGBA{0xf1, 0xf5, 0xf9, 0xff}
	glass0 = color.NRGBA{0x38, 0x6f, 0xa4, 0xff}
	glass1 = color.NRGBA{0x12, 0x26, 0x3f, 0xff}
	green  = color.NRGBA{0x4a, 0xde, 0x80, 0xff}
	shine  = color.NRGBA{0xff, 0xff, 0xff, 0x70}
)

type pt struct{ X, Y float64 }

type leaf struct {
	base, tip pt
	width     float64
}

// appIcon is the full-color icon: a rounded square of the macOS icon grid
// (824 of 1024, radius 185) with the lens and the shoot.
func appIcon(size int) *image.NRGBA {
	img := image.NewNRGBA(image.Rect(0, 0, size, size))
	s := float64(size) / 100
	inset, side, radius := 9.5525, 80.895, 18.07 // 1024 grid: 100, 824, 185
	sq := newPath(s)
	sq.roundRect(inset, inset, side, side, radius)
	sq.fill(img, gradient(size, bg0, bg1))

	// The shoot behind the ring, so it grows out of it.
	// Each shape is a path of its own: overlapping shapes in one path cancel
	// where they wind the other way.
	for _, add := range []func(*path){
		func(p *path) { p.stroke(stem, stemW) },
		func(p *path) { p.circle(stem[0], stemW/2) },
		func(p *path) { p.circle(stem[3], stemW/2) },
		func(p *path) { p.leaf(leaf1) },
		func(p *path) { p.leaf(leaf2) },
	} {
		sh := newPath(s)
		add(sh)
		sh.fill(img, image.NewUniform(green))
	}

	gl := newPath(s)
	gl.circle(lensC, lensR-ringW/2)
	gl.fill(img, gradient(size, glass0, glass1))
	hl := newPath(s) // a highlight on the glass
	hl.circle(pt{lensC.X - 8, lensC.Y - 8}, 4.5)
	hl.fill(img, image.NewUniform(shine))

	rg := newPath(s)
	rg.ring(lensC, lensR+ringW/2, lensR-ringW/2)
	rg.fill(img, image.NewUniform(ring))
	return img
}

// trayIcon is the template: the same drawing, black on transparent, with
// thicker lines for 16 points.
func trayIcon(size int) *image.NRGBA {
	return trayDrawing(size, color.NRGBA{A: 255})
}

// trayRecIcon shows while the camera records: the drawing in the recording
// red, its lens filled, in colour (not a template), which reads on light and
// dark menu bars alike.
func trayRecIcon(size int) *image.NRGBA {
	red := color.NRGBA{R: 0xE5, G: 0x37, B: 0x2C, A: 255}
	img := trayDrawing(size, red)
	p := newPath(float64(size) / 100)
	p.circle(pt{50, 63}, 15)
	p.fill(img, image.NewUniform(red))
	return img
}

func trayDrawing(size int, col color.NRGBA) *image.NRGBA {
	img := image.NewNRGBA(image.Rect(0, 0, size, size))
	s := float64(size) / 100
	ink := image.NewUniform(col)
	p := newPath(s)
	c, r, w := pt{50, 63}, 29.0, 11.0
	p.ring(c, r+w/2, r-w/2)
	p.fill(img, ink)
	st := [4]pt{{50, 30}, {50, 25}, {50.5, 21}, {51, 17}}
	for _, add := range []func(*path){
		func(p *path) { p.stroke(st, 9) },
		func(p *path) { p.circle(st[0], 4.5) },
		func(p *path) { p.circle(st[3], 4.5) },
		func(p *path) { p.leaf(leaf{base: pt{51, 18}, tip: pt{20, 9}, width: 10}) },
		func(p *path) { p.leaf(leaf{base: pt{51, 18}, tip: pt{82, 5}, width: 10}) },
	} {
		sh := newPath(s)
		add(sh)
		sh.fill(img, ink)
	}
	return img
}

func gradient(size int, top, bottom color.NRGBA) image.Image {
	g := image.NewNRGBA(image.Rect(0, 0, size, size))
	for y := 0; y < size; y++ {
		t := float64(y) / float64(size-1)
		mix := func(a, b uint8) uint8 { return uint8(float64(a) + (float64(b)-float64(a))*t + 0.5) }
		c := color.NRGBA{mix(top.R, bottom.R), mix(top.G, bottom.G), mix(top.B, bottom.B), 0xff}
		draw.Draw(g, image.Rect(0, y, size, y+1), image.NewUniform(c), image.Point{}, draw.Src)
	}
	return g
}

// path draws on the 100-unit grid, scaled to pixels.
type path struct {
	z *vector.Rasterizer
	s float64
}

func newPath(scale float64) *path {
	n := int(math.Round(100 * scale))
	return &path{z: vector.NewRasterizer(n, n), s: scale}
}

func (p *path) f(v float64) float32 { return float32(v * p.s) }
func (p *path) move(a pt)           { p.z.MoveTo(p.f(a.X), p.f(a.Y)) }
func (p *path) line(a pt)           { p.z.LineTo(p.f(a.X), p.f(a.Y)) }
func (p *path) cube(b, c, d pt) {
	p.z.CubeTo(p.f(b.X), p.f(b.Y), p.f(c.X), p.f(c.Y), p.f(d.X), p.f(d.Y))
}

func (p *path) fill(dst draw.Image, src image.Image) {
	p.z.Draw(dst, dst.Bounds(), src, image.Point{})
}

// circle adds a circle, clockwise; ccw counterclockwise (a hole in a ring).
const kappa = 0.5522847498

func (p *path) circle(c pt, r float64) { p.arc(c, r, false) }

func (p *path) arc(c pt, r float64, ccw bool) {
	k := r * kappa
	if !ccw {
		p.move(pt{c.X + r, c.Y})
		p.cube(pt{c.X + r, c.Y + k}, pt{c.X + k, c.Y + r}, pt{c.X, c.Y + r})
		p.cube(pt{c.X - k, c.Y + r}, pt{c.X - r, c.Y + k}, pt{c.X - r, c.Y})
		p.cube(pt{c.X - r, c.Y - k}, pt{c.X - k, c.Y - r}, pt{c.X, c.Y - r})
		p.cube(pt{c.X + k, c.Y - r}, pt{c.X + r, c.Y - k}, pt{c.X + r, c.Y})
	} else {
		p.move(pt{c.X + r, c.Y})
		p.cube(pt{c.X + r, c.Y - k}, pt{c.X + k, c.Y - r}, pt{c.X, c.Y - r})
		p.cube(pt{c.X - k, c.Y - r}, pt{c.X - r, c.Y - k}, pt{c.X - r, c.Y})
		p.cube(pt{c.X - r, c.Y + k}, pt{c.X - k, c.Y + r}, pt{c.X, c.Y + r})
		p.cube(pt{c.X + k, c.Y + r}, pt{c.X + r, c.Y + k}, pt{c.X + r, c.Y})
	}
	p.z.ClosePath()
}

// ring is a circle with a hole: the hole winds the other way.
func (p *path) ring(c pt, outer, inner float64) {
	p.arc(c, outer, false)
	p.arc(c, inner, true)
}

func (p *path) roundRect(x, y, w, h, r float64) {
	k := r * (1 - kappa)
	p.move(pt{x + r, y})
	p.line(pt{x + w - r, y})
	p.cube(pt{x + w - k, y}, pt{x + w, y + k}, pt{x + w, y + r})
	p.line(pt{x + w, y + h - r})
	p.cube(pt{x + w, y + h - k}, pt{x + w - k, y + h}, pt{x + w - r, y + h})
	p.line(pt{x + r, y + h})
	p.cube(pt{x + k, y + h}, pt{x, y + h - k}, pt{x, y + h - r})
	p.line(pt{x, y + r})
	p.cube(pt{x, y + k}, pt{x + k, y}, pt{x + r, y})
	p.z.ClosePath()
}

// stroke adds a cubic curve drawn w wide (the caller rounds its ends).
func (p *path) stroke(c [4]pt, w float64) {
	const n = 32
	at := func(t float64) pt {
		u := 1 - t
		return pt{
			u*u*u*c[0].X + 3*u*u*t*c[1].X + 3*u*t*t*c[2].X + t*t*t*c[3].X,
			u*u*u*c[0].Y + 3*u*u*t*c[1].Y + 3*u*t*t*c[2].Y + t*t*t*c[3].Y,
		}
	}
	left, right := make([]pt, 0, n+1), make([]pt, 0, n+1)
	for i := 0; i <= n; i++ {
		t := float64(i) / n
		a, b := at(math.Max(t-0.01, 0)), at(math.Min(t+0.01, 1))
		dx, dy := b.X-a.X, b.Y-a.Y
		l := math.Hypot(dx, dy)
		nx, ny := -dy/l*w/2, dx/l*w/2
		q := at(t)
		left = append(left, pt{q.X + nx, q.Y + ny})
		right = append(right, pt{q.X - nx, q.Y - ny})
	}
	p.move(left[0])
	for _, q := range left[1:] {
		p.line(q)
	}
	for i := len(right) - 1; i >= 0; i-- {
		p.line(right[i])
	}
	p.z.ClosePath()
}

// leaf adds a pointed leaf from base to tip, width at its widest.
func (p *path) leaf(l leaf) {
	dx, dy := l.tip.X-l.base.X, l.tip.Y-l.base.Y
	n := math.Hypot(dx, dy)
	nx, ny := -dy/n*l.width, dx/n*l.width
	a := pt{l.base.X + dx*0.25 + nx, l.base.Y + dy*0.25 + ny}
	b := pt{l.base.X + dx*0.7 + nx*0.8, l.base.Y + dy*0.7 + ny*0.8}
	c := pt{l.base.X + dx*0.7 - nx*0.8, l.base.Y + dy*0.7 - ny*0.8}
	d := pt{l.base.X + dx*0.25 - nx, l.base.Y + dy*0.25 - ny}
	p.move(l.base)
	p.cube(a, b, l.tip)
	p.cube(c, d, l.base)
	p.z.ClosePath()
}
