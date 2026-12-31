package scenes

import (
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"

	"zigzag/internal/engine"
	"zigzag/internal/level"
	"zigzag/internal/world"
)

// Все рисунки игры строятся из простых фигур, поэтому файлы с картинками
// не нужны. Функции получают центр рисунка (x, y) и время t для анимации.

// engineColor — короткое имя для типа цвета, которым пользуется движок.
type engineColor = color.NRGBA

// cell — размер клетки поля на экране.
const cell = 30.0

// theme — цвета одной главы.
type theme struct{ floor, wall engineColor }

// themes — оформление глав, индекс — level.Chapter.
var themes = [len(level.ChapterNames)]theme{
	{engine.RGB(0x16261c), engine.RGB(0x5f9e58)}, // Сад
	{engine.RGB(0x1f2418), engine.RGB(0x9a8f4e)}, // Болото
	{engine.RGB(0x152433), engine.RGB(0x5b9bc9)}, // Ледник
	{engine.RGB(0x261d1a), engine.RGB(0xc07a4a)}, // Фабрика
	{engine.RGB(0x1c1530), engine.RGB(0x9168d8)}, // Бездна
}

var (
	colMud       = engine.RGB(0x6b4a26)
	colIce       = engine.RGB(0xa9e2f7)
	colSnake     = engine.RGB(0x7ddc5a)
	colSnakeDark = engine.RGB(0x2f6b2a)
	portalColors = []engineColor{engine.RGB(0xb66bff), engine.RGB(0xff9a3c), engine.RGB(0x3cd6ff)}
)

// drawTile рисует неподвижную клетку с левым верхним углом (x, y).
// Порталы и ворота анимированы, их рисуют drawPortal и drawGate.
func drawTile(dst *ebiten.Image, t level.Tile, x, y float64, th theme) {
	switch t {
	case level.Wall:
		// Светлый верх и тёмный низ создают впечатление объёма.
		engine.Rect(dst, x, y, cell, cell, engine.Mix(th.wall, engine.RGB(0), 0.45))
		engine.Rect(dst, x+1, y+1, cell-2, cell-5, th.wall)
		engine.Rect(dst, x+1, y+1, cell-2, 4, engine.Mix(th.wall, engine.RGB(0xffffff), 0.35))
	case level.Mud:
		engine.Rect(dst, x, y, cell, cell, colMud)
		engine.Circle(dst, x+9, y+11, 4, engine.Mix(colMud, engine.RGB(0), 0.35))
		engine.Circle(dst, x+21, y+20, 3, engine.Mix(colMud, engine.RGB(0), 0.35))
	case level.Ice:
		engine.Rect(dst, x, y, cell, cell, engine.Mix(th.floor, colIce, 0.7))
		white := engine.WithAlpha(engine.RGB(0xffffff), 0.6)
		engine.Line(dst, x+6, y+20, x+18, y+8, 2, white)
		engine.Line(dst, x+15, y+23, x+23, y+15, 2, white)
	}
}

// drawItem рисует предмет.
func drawItem(dst *ebiten.Image, kind world.ItemKind, x, y, t float64) {
	y += math.Sin(t*4+x) * 1.5 // лёгкое покачивание, у каждого предмета своё
	white := engine.RGB(0xffffff)
	switch kind {
	case world.Apple:
		engine.Circle(dst, x, y+1, 10, engine.RGB(0xe23b3b))
		engine.Circle(dst, x-4, y-3, 3, engine.WithAlpha(white, 0.6))
		engine.Line(dst, x, y-8, x+2, y-13, 2.5, engine.RGB(0x8a5a2b))
		engine.Circle(dst, x+6, y-11, 3.5, colSnake)
	case world.Gold:
		engine.Circle(dst, x, y, 15, engine.WithAlpha(colGold, 0.2+0.1*math.Sin(t*6)))
		engine.Polygon(dst, engine.Star(x, y, 13, 5.5, 5, t), colGold)
	case world.Slow:
		engine.Circle(dst, x, y, 12, engine.RGB(0x3c8dff))
		engine.Circle(dst, x, y, 9, white)
		s, c := math.Sincos(t * 2)
		engine.Line(dst, x, y, x+7*c, y+7*s, 2, engine.RGB(0x1c2f55))
		engine.Line(dst, x, y, x, y-5, 2, engine.RGB(0x1c2f55))
	case world.Scissors:
		open := 4 + 2*math.Sin(t*6) // лезвия щёлкают
		engine.Line(dst, x-6, y+7, x+open, y-12, 3, engine.RGB(0xd5dbe6))
		engine.Line(dst, x+6, y+7, x-open, y-12, 3, engine.RGB(0xd5dbe6))
		engine.Ring(dst, x-6, y+8, 4, 2.5, engine.RGB(0xff8a3c))
		engine.Ring(dst, x+6, y+8, 4, 2.5, engine.RGB(0xff8a3c))
	case world.Heart:
		drawHeart(dst, x, y, 1+0.1*math.Sin(t*8))
	case world.Poison:
		engine.Rect(dst, x-3.5, y, 7, 12, engine.RGB(0xe8e0cf))
		var cap []engine.Vec // шляпка — верхняя половина круга
		for i := range 13 {
			s, c := math.Sincos(math.Pi * (1 + float64(i)/12))
			cap = append(cap, engine.Vec{X: x + 13*c, Y: y + 3 + 14*s})
		}
		engine.Polygon(dst, cap, engine.RGB(0xb5309b))
		for _, p := range []engine.Vec{{X: -6, Y: -2}, {X: 1, Y: -7}, {X: 6, Y: -1}} {
			engine.Circle(dst, x+p.X, y+p.Y, 2, white)
		}
	}
}

// drawHeart рисует сердце; k — масштаб.
func drawHeart(dst *ebiten.Image, x, y, k float64) {
	c := engine.RGB(0xff4f74)
	engine.Circle(dst, x-5*k, y-3*k, 6*k, c)
	engine.Circle(dst, x+5*k, y-3*k, 6*k, c)
	engine.Polygon(dst, []engine.Vec{{X: x - 10.4*k, Y: y - 0.4*k}, {X: x + 10.4*k, Y: y - 0.4*k}, {X: x, Y: y + 11*k}}, c)
}

// drawExit рисует открытый выход с уровня.
func drawExit(dst *ebiten.Image, x, y, t float64) {
	pulse := math.Mod(t, 1) // расходящееся кольцо привлекает внимание
	engine.Ring(dst, x, y, 10+18*pulse, 2, engine.WithAlpha(colAccent, 1-pulse))
	engine.Circle(dst, x, y, 13, engine.RGB(0x0d3d18))
	engine.Ring(dst, x, y, 13, 3, colAccent)
	engine.Polygon(dst, engine.Star(x, y, 9, 4, 4, -t*2), engine.RGB(0xeaffdf))
}

// drawSaw рисует вращающуюся пилу.
func drawSaw(dst *ebiten.Image, x, y, t float64) {
	engine.Polygon(dst, engine.Star(x, y, 15, 10, 10, t*7), engine.RGB(0xc3cad6))
	engine.Circle(dst, x, y, 8, engine.RGB(0x8791a3))
	engine.Circle(dst, x, y, 3, colDanger)
}

// drawPortal рисует портал. Парные порталы имеют одинаковый index и цвет.
func drawPortal(dst *ebiten.Image, x, y, t float64, index int) {
	c := portalColors[index%len(portalColors)]
	engine.Circle(dst, x, y, 14, engine.Mix(c, engine.RGB(0), 0.65))
	for i := range 3 { // кольца сжимаются к центру
		k := math.Mod(t*0.7+float64(i)/3, 1)
		engine.Ring(dst, x, y, 14*(1-k)+1, 2, engine.WithAlpha(c, 0.3+k))
	}
	engine.Ring(dst, x, y, 14, 2.5, c)
}

// drawGate рисует лазерные ворота от центра клетки a до центра клетки b.
func drawGate(dst *ebiten.Image, a, b engine.Vec, state level.GateState, t float64) {
	// Продлеваем луч до краёв крайних клеток.
	if length := math.Hypot(b.X-a.X, b.Y-a.Y); length > 0 {
		ux, uy := (b.X-a.X)/length*12, (b.Y-a.Y)/length*12
		a, b = engine.Vec{X: a.X - ux, Y: a.Y - uy}, engine.Vec{X: b.X + ux, Y: b.Y + uy}
	}
	switch state {
	case level.GateClosed:
		engine.Line(dst, a.X, a.Y, b.X, b.Y, 12+2*math.Sin(t*30), engine.WithAlpha(colDanger, 0.35))
		engine.Line(dst, a.X, a.Y, b.X, b.Y, 4, engine.RGB(0xffd0d0))
	case level.GateWarning:
		if int(t*8)%2 == 0 {
			engine.Line(dst, a.X, a.Y, b.X, b.Y, 3, engine.WithAlpha(colGold, 0.8))
		}
	case level.GateOpen:
		engine.Line(dst, a.X, a.Y, b.X, b.Y, 1.5, engine.WithAlpha(colDanger, 0.25))
	}
	engine.Circle(dst, a.X, a.Y, 5, colDanger)
	engine.Circle(dst, b.X, b.Y, 5, colDanger)
}

// drawEyes рисует глаза змейки; (dx, dy) — единичный вектор взгляда.
func drawEyes(dst *ebiten.Image, x, y, dx, dy float64) {
	for _, side := range []float64{-1, 1} {
		// Вектор (−dy, dx) перпендикулярен взгляду: он разводит глаза в стороны.
		ex, ey := x+dx*4-dy*side*5.5, y+dy*4+dx*side*5.5
		engine.Circle(dst, ex, ey, 4, engine.RGB(0xffffff))
		engine.Circle(dst, ex+dx*1.6, ey+dy*1.6, 2, engine.RGB(0x101010))
	}
}

// drawLogo рисует название игры со змейкой, ползущей зигзагом.
func drawLogo(dst *ebiten.Image, t float64) {
	engine.Title(dst, "ЗИГЗАГ", engine.ScreenW/2, 80, 84, colAccent, engine.AlignCenter)
	var pts []engine.Vec
	for i := range 41 {
		x := 440 + float64(i)*10
		pts = append(pts, engine.Vec{X: x, Y: 172 + 14*math.Sin(x/28-t*4)})
	}
	engine.Polyline(dst, pts, 24, colSnakeDark)
	engine.Polyline(dst, pts, 18, colSnake)
	head := pts[len(pts)-1]
	engine.Circle(dst, head.X, head.Y, 15, colSnake)
	drawEyes(dst, head.X, head.Y, 1, 0)
}
