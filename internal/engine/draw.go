package engine

import (
	"bytes"
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"golang.org/x/image/font/gofont/gobold"
	"golang.org/x/image/font/gofont/goregular"
)

// ---------------------------------------------------------------------------
// Цвета

// RGB создаёт непрозрачный цвет из числа вида 0xRRGGBB.
func RGB(hex uint32) color.NRGBA {
	return color.NRGBA{R: uint8(hex >> 16), G: uint8(hex >> 8), B: uint8(hex), A: 255}
}

// WithAlpha умножает непрозрачность цвета на a (0…1).
func WithAlpha(c color.NRGBA, a float64) color.NRGBA {
	c.A = uint8(float64(c.A) * min(max(a, 0), 1))
	return c
}

// Mix смешивает цвета: t=0 даёт a, t=1 даёт b.
func Mix(a, b color.NRGBA, t float64) color.NRGBA {
	t = min(max(t, 0), 1)
	lerp := func(x, y uint8) uint8 { return uint8(float64(x) + (float64(y)-float64(x))*t) }
	return color.NRGBA{R: lerp(a.R, b.R), G: lerp(a.G, b.G), B: lerp(a.B, b.B), A: lerp(a.A, b.A)}
}

// ---------------------------------------------------------------------------
// Фигуры. Тонкие обёртки над пакетом vector: он работает с float32,
// а вся игра — с float64.

// Rect рисует закрашенный прямоугольник.
func Rect(dst *ebiten.Image, x, y, w, h float64, c color.Color) {
	vector.FillRect(dst, float32(x), float32(y), float32(w), float32(h), c, false)
}

// Frame рисует рамку прямоугольника.
func Frame(dst *ebiten.Image, x, y, w, h, width float64, c color.Color) {
	vector.StrokeRect(dst, float32(x), float32(y), float32(w), float32(h), float32(width), c, true)
}

// Circle рисует закрашенный круг.
func Circle(dst *ebiten.Image, x, y, r float64, c color.Color) {
	vector.FillCircle(dst, float32(x), float32(y), float32(r), c, true)
}

// Ring рисует окружность.
func Ring(dst *ebiten.Image, x, y, r, width float64, c color.Color) {
	vector.StrokeCircle(dst, float32(x), float32(y), float32(r), float32(width), c, true)
}

// Line рисует отрезок.
func Line(dst *ebiten.Image, x0, y0, x1, y1, width float64, c color.Color) {
	vector.StrokeLine(dst, float32(x0), float32(y0), float32(x1), float32(y1), float32(width), c, true)
}

// Vec — точка или вектор на экране.
type Vec struct{ X, Y float64 }

// Polygon рисует закрашенный многоугольник.
func Polygon(dst *ebiten.Image, pts []Vec, c color.Color) {
	op := &vector.DrawPathOptions{AntiAlias: true}
	op.ColorScale.ScaleWithColor(c)
	p := path(pts)
	p.Close()
	vector.FillPath(dst, p, nil, op)
}

// Polyline рисует ломаную со скруглёнными концами и изгибами.
func Polyline(dst *ebiten.Image, pts []Vec, width float64, c color.Color) {
	op := &vector.DrawPathOptions{AntiAlias: true}
	op.ColorScale.ScaleWithColor(c)
	vector.StrokePath(dst, path(pts), &vector.StrokeOptions{
		Width: float32(width), LineCap: vector.LineCapRound, LineJoin: vector.LineJoinRound,
	}, op)
}

func path(pts []Vec) *vector.Path {
	var p vector.Path
	for i, v := range pts {
		if i == 0 {
			p.MoveTo(float32(v.X), float32(v.Y))
		} else {
			p.LineTo(float32(v.X), float32(v.Y))
		}
	}
	return &p
}

// Star возвращает вершины звезды с n лучами: внешний радиус r1, внутренний r2.
func Star(x, y, r1, r2 float64, n int, angle float64) []Vec {
	pts := make([]Vec, 0, n*2)
	for i := range n * 2 {
		r := r1
		if i%2 == 1 {
			r = r2
		}
		s, c := math.Sincos(angle + float64(i)*math.Pi/float64(n))
		pts = append(pts, Vec{x + r*c, y + r*s})
	}
	return pts
}

// ---------------------------------------------------------------------------
// Текст

// Align — выравнивание текста относительно заданной точки.
type Align = text.Align

// Варианты выравнивания.
const (
	AlignLeft   = text.AlignStart
	AlignCenter = text.AlignCenter
	AlignRight  = text.AlignEnd
)

// Шрифты Go встроены в программу и содержат кириллицу.
var (
	regular = loadFont(goregular.TTF)
	bold    = loadFont(gobold.TTF)
)

func loadFont(ttf []byte) *text.GoTextFaceSource {
	src, err := text.NewGoTextFaceSource(bytes.NewReader(ttf))
	if err != nil {
		panic(err) // шрифт вкомпилирован в программу, ошибка здесь невозможна
	}
	return src
}

// Text пишет строку обычным шрифтом. Точка (x, y) — середина строки по высоте
// и её начало, центр или конец по ширине, в зависимости от align.
func Text(dst *ebiten.Image, s string, x, y, size float64, c color.Color, align Align) {
	drawText(dst, regular, s, x, y, size, c, align)
}

// Title пишет строку жирным шрифтом с тенью.
func Title(dst *ebiten.Image, s string, x, y, size float64, c color.NRGBA, align Align) {
	shadow := WithAlpha(color.NRGBA{A: 150}, float64(c.A)/255)
	drawText(dst, bold, s, x+size/18, y+size/18, size, shadow, align)
	drawText(dst, bold, s, x, y, size, c, align)
}

func drawText(dst *ebiten.Image, src *text.GoTextFaceSource, s string, x, y, size float64, c color.Color, align Align) {
	op := &text.DrawOptions{}
	op.GeoM.Translate(x, y)
	op.ColorScale.ScaleWithColor(c)
	op.PrimaryAlign = align
	op.SecondaryAlign = text.AlignCenter
	text.Draw(dst, s, &text.GoTextFace{Source: src, Size: size}, op)
}
