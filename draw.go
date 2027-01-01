package main

import (
	"bytes"
	_ "embed"
	"image"
	"image/color"
	"image/png"
	"strings"

	"golang.org/x/image/draw"
	"golang.org/x/image/font"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/fixed"
	"golang.org/x/image/vector"
)

// The whole window is drawn here, as a picture. window_windows.go only shows it and handles the mouse.

const (
	windowW, windowH = 560, 330
	headerH          = 52
)

var (
	//go:embed art/FiraSansCondensed-Regular.ttf
	regularFile []byte
	//go:embed art/FiraSansCondensed-Medium.ttf
	mediumFile []byte
	//go:embed art/FiraSansCondensed-SemiBold.ttf
	boldFile []byte
	//go:embed art/shield.png
	shieldFile []byte
)

// The addon's own colors.
var (
	back     = rgb(0x14110c)
	title    = rgb(0x2a2317)
	edge     = rgb(0x7a6536)
	line     = rgb(0x4a3f28)
	gold     = rgb(0xffd100)
	white    = rgb(0xf2ead6)
	soft     = rgb(0xc9b57c)
	good     = rgb(0x8fdc8f)
	bad      = rgb(0xff8a80)
	field    = rgb(0x0a0906)
	red      = rgb(0x7d1511)
	redOn    = rgb(0x9c1d17)
	redEdge  = rgb(0xc0392b)
	dark     = rgb(0x2a251d)
	darkOn   = rgb(0x3a3327)
	darkEdge = rgb(0x6b5a36)
)

func rgb(n uint32) color.RGBA { return color.RGBA{uint8(n >> 16), uint8(n >> 8), uint8(n), 255} }

type action int

const (
	doClose action = iota
	doRetry
	doChoose
)

type button struct {
	label string
	do    action
}

// view is everything the window can show. The first button is the main one.
type view struct {
	head, version, detail string
	color                 color.RGBA
	busy                  bool
	progress              float64 // 0 to 1 while downloading
	buttons               []button
}

type box struct{ x, y, w, h float32 }

func (b box) has(x, y float32) bool { return x >= b.x && x < b.x+b.w && y >= b.y && y < b.y+b.h }

var closeBox = box{windowW - 46, 8, 36, 36}

// buttonBoxes puts the buttons at the bottom right, the main one last.
func buttonBoxes(buttons []button) []box {
	boxes, x := make([]box, len(buttons)), float32(windowW-24)
	for i := range buttons {
		x -= 150
		boxes[i] = box{x, windowH - 62, 150, 42}
		x -= 12
	}
	return boxes
}

type painter struct {
	img    *image.RGBA
	scale  float32
	faces  map[string]font.Face
	shield image.Image
}

func newPainter(scale float32) *painter {
	p := &painter{scale: scale, faces: map[string]font.Face{}}
	p.img = image.NewRGBA(image.Rect(0, 0, int(windowW*scale+.5), int(windowH*scale+.5)))
	full, err := png.Decode(bytes.NewReader(shieldFile))
	if err != nil {
		panic(err) // the file is inside the program
	}
	size := int(128 * scale)
	small := image.NewRGBA(image.Rect(0, 0, size, size))
	draw.CatmullRom.Scale(small, small.Bounds(), full, full.Bounds(), draw.Src, nil)
	p.shield = small
	return p
}

func (p *painter) face(name string, file []byte, size float32) font.Face {
	key := name + string(rune(int(size)))
	if p.faces[key] == nil {
		parsed, err := opentype.Parse(file)
		if err != nil {
			panic(err)
		}
		face, err := opentype.NewFace(parsed, &opentype.FaceOptions{Size: float64(size * p.scale), DPI: 72, Hinting: font.HintingNone})
		if err != nil {
			panic(err)
		}
		p.faces[key] = face
	}
	return p.faces[key]
}

func (p *painter) regular(size float32) font.Face { return p.face("r", regularFile, size) }
func (p *painter) medium(size float32) font.Face  { return p.face("m", mediumFile, size) }
func (p *painter) bold(size float32) font.Face    { return p.face("b", boldFile, size) }

func (p *painter) width(face font.Face, text string) float32 {
	return float32(font.MeasureString(face, text)) / 64 / p.scale
}

// text writes one line; y is its baseline.
func (p *painter) text(face font.Face, x, y float32, c color.Color, text string) {
	(&font.Drawer{Dst: p.img, Src: image.NewUniform(c), Face: face,
		Dot: fixed.Point26_6{X: fixed.Int26_6(x * p.scale * 64), Y: fixed.Int26_6(y * p.scale * 64)}}).DrawString(text)
}

// wrap splits the text into lines no wider than w.
func (p *painter) wrap(face font.Face, text string, w float32) []string {
	var lines []string
	now := ""
	for _, word := range strings.Fields(text) {
		if next := strings.TrimSpace(now + " " + word); now == "" || p.width(face, next) <= w {
			now = next
		} else {
			lines, now = append(lines, now), word
		}
	}
	return append(lines, now)
}

func (p *painter) round(b box, r float32, c color.Color) {
	s := p.scale
	x, y, X, Y := b.x*s, b.y*s, (b.x+b.w)*s, (b.y+b.h)*s
	r = min(r, b.w/2, b.h/2) * s
	k := r * .4477
	v := vector.NewRasterizer(p.img.Bounds().Dx(), p.img.Bounds().Dy())
	v.MoveTo(x+r, y)
	v.LineTo(X-r, y)
	v.CubeTo(X-k, y, X, y+k, X, y+r)
	v.LineTo(X, Y-r)
	v.CubeTo(X, Y-k, X-k, Y, X-r, Y)
	v.LineTo(x+r, Y)
	v.CubeTo(x+k, Y, x, Y-k, x, Y-r)
	v.LineTo(x, y+r)
	v.CubeTo(x, y+k, x+k, y, x+r, y)
	v.ClosePath()
	v.Draw(p.img, p.img.Bounds(), image.NewUniform(c), image.Point{})
}

func (p *painter) framed(b box, r float32, fill, border color.Color) {
	p.round(b, r, border)
	p.round(box{b.x + 1, b.y + 1, b.w - 2, b.h - 2}, r-1, fill)
}

// paint draws the window. hover is the button under the mouse: -1 none, -2 the close cross. beat moves the busy bar, from 0 to 1.
func (p *painter) paint(v view, hover int, beat float32) *image.RGBA {
	p.framed(box{0, 0, windowW, windowH}, 0, back, edge)
	p.round(box{1, 1, windowW - 2, headerH - 1}, 0, title)
	p.round(box{1, headerH, windowW - 2, 1}, 0, edge)
	p.text(p.bold(22), 22, 34, gold, "Imperial Raiders EPGP")
	cross, c := p.medium(26), soft
	if hover == -2 {
		c = bad
	}
	p.text(cross, closeBox.x+(closeBox.w-p.width(cross, "×"))/2, 35, c, "×")

	at := image.Pt(int(30*p.scale), int(82*p.scale))
	draw.Draw(p.img, p.shield.Bounds().Add(at), p.shield, image.Point{}, draw.Over)

	const left, wide = 186, windowW - 186 - 28
	y := float32(112)
	for _, one := range p.wrap(p.bold(28), v.head, wide) {
		p.text(p.bold(28), left, y, v.color, one)
		y += 32
	}
	if v.version != "" {
		p.text(p.medium(22), left, y, gold, v.version)
		y += 30
	}
	for _, one := range p.wrap(p.regular(18), v.detail, wide) {
		p.text(p.regular(18), left, y, soft, one)
		y += 24
	}
	if v.busy {
		bar := box{left, 196, wide, 14}
		p.framed(bar, 7, field, darkEdge)
		inside := box{bar.x + 2, bar.y + 2, bar.w - 4, bar.h - 4}
		if v.progress > 0 {
			p.round(box{inside.x, inside.y, max(inside.h, inside.w*float32(min(v.progress, 1))), inside.h}, 5, gold)
		} else {
			part := inside.w * .28
			p.round(box{inside.x + (inside.w-part)*beat, inside.y, part, inside.h}, 5, gold)
		}
	}
	for i, b := range buttonBoxes(v.buttons) {
		fill, border, ink := dark, darkEdge, white
		if i == 0 {
			fill, border, ink = red, redEdge, gold
		}
		if hover == i {
			if i == 0 {
				fill = redOn
			} else {
				fill = darkOn
			}
		}
		p.framed(b, 5, fill, border)
		face, label := p.bold(18), v.buttons[i].label
		p.text(face, b.x+(b.w-p.width(face, label))/2, b.y+27, ink, label)
	}
	return p.img
}
