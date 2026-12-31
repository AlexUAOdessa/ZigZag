package scenes

import (
	"fmt"
	"math"
	"math/rand/v2"
	"strconv"

	"github.com/hajimehoshi/ebiten/v2"

	"zigzag/internal/engine"
	"zigzag/internal/geom"
	"zigzag/internal/level"
	"zigzag/internal/world"
)

// Положение поля на экране. Сверху остаётся место для счёта.
const (
	fieldX = (engine.ScreenW - level.W*cell) / 2
	fieldY = 92.0
	fieldW = level.W * cell
	fieldH = level.H * cell
)

// center возвращает экранные координаты центра клетки.
func center(p geom.Point) (x, y float64) {
	return fieldX + (float64(p.X)+0.5)*cell, fieldY + (float64(p.Y)+0.5)*cell
}

// between возвращает точку на пути между центрами клеток a и b (t от 0 до 1).
func between(a, b geom.Point, t float64) engine.Vec {
	ax, ay := center(a)
	bx, by := center(b)
	return engine.Vec{X: ax + (bx-ax)*t, Y: ay + (by-ay)*t}
}

// prepareField один раз рисует неподвижную часть уровня в отдельную картинку.
// Каждый кадр копируется она целиком — это намного быстрее, чем заново
// рисовать 800 клеток.
func (s *play) prepareField() {
	l := s.world.Level
	th := themes[level.Chapter(l.Number)]
	s.field = ebiten.NewImage(int(fieldW), int(fieldH))
	s.field.Fill(th.floor)
	s.portals = map[geom.Point]int{}
	light := engine.Mix(th.floor, engine.RGB(0xffffff), 0.035)
	for y := range level.H {
		for x := range level.W {
			p := geom.Point{X: x, Y: y}
			px, py := float64(x)*cell, float64(y)*cell
			if (x+y)%2 == 0 { // едва заметная шахматная сетка помогает целиться
				engine.Rect(s.field, px, py, cell, cell, light)
			}
			drawTile(s.field, l.At(p), px, py, th)
			if _, known := s.portals[p]; l.At(p) == level.Portal && !known {
				n := len(s.portals) / 2
				s.portals[p], s.portals[l.PortalPair(p)] = n, n
			}
		}
	}
}

func (s *play) Draw(screen *ebiten.Image) {
	w := s.world
	screen.Fill(colBack)

	op := &ebiten.DrawImageOptions{}
	op.GeoM.Translate(fieldX, fieldY)
	screen.DrawImage(s.field, op)

	for i := range w.Level.Gates {
		g := &w.Level.Gates[i]
		a, b := g.Cells[0], g.Cells[len(g.Cells)-1]
		drawGate(screen, between(a, a, 0), between(b, b, 0), g.State(w.Time), s.time)
	}
	for p, n := range s.portals {
		x, y := center(p)
		drawPortal(screen, x, y, s.time, n)
	}
	if w.ExitOpen {
		x, y := center(w.Exit)
		drawExit(screen, x, y, s.time)
	}
	for _, it := range w.Items {
		// Временный предмет перед исчезновением мигает.
		if it.Kind != world.Apple && it.TTL < 2.5 && int(it.TTL*8)%2 == 0 {
			continue
		}
		x, y := center(it.Pos)
		drawItem(screen, it.Kind, x, y, s.time)
	}
	s.drawSnake(screen)
	for i := range w.Patrols {
		p := &w.Patrols[i]
		v := between(p.Prev, p.Pos, p.Progress())
		drawSaw(screen, v.X, v.Y, s.time)
	}
	s.drawBorder(screen)
	s.particles.Draw(screen)
	s.shakeScreen(screen)
	s.drawHUD(screen)
	s.drawOverlay(screen)
}

// shakeScreen сдвигает уже нарисованное поле на случайные несколько пикселей.
func (s *play) shakeScreen(screen *ebiten.Image) {
	if s.shake < 0.5 || s.paused {
		return
	}
	// Картинку нельзя рисовать саму на себя, поэтому нужна временная копия.
	b := screen.Bounds()
	tmp := ebiten.NewImage(b.Dx(), b.Dy())
	defer tmp.Deallocate()
	tmp.DrawImage(screen, nil)
	screen.Fill(colBack)
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Translate((rand.Float64()*2-1)*s.shake, (rand.Float64()*2-1)*s.shake)
	screen.DrawImage(tmp, op)
}

// drawBorder рисует границу поля: сплошную, если она смертельна, и
// пунктирную, если сквозь неё можно пройти.
func (s *play) drawBorder(dst *ebiten.Image) {
	if !s.world.Diff.WrapEdges {
		engine.Frame(dst, fieldX-3, fieldY-3, fieldW+6, fieldH+6, 6, themes[level.Chapter(s.world.Level.Number)].wall)
		return
	}
	c := engine.WithAlpha(colText, 0.45)
	for x := 0.0; x < fieldW; x += cell {
		engine.Rect(dst, fieldX+x+6, fieldY-3, cell-12, 3, c)
		engine.Rect(dst, fieldX+x+6, fieldY+fieldH, cell-12, 3, c)
	}
	for y := 0.0; y < fieldH; y += cell {
		engine.Rect(dst, fieldX-3, fieldY+y+6, 3, cell-12, c)
		engine.Rect(dst, fieldX+fieldW, fieldY+y+6, 3, cell-12, c)
	}
}

// drawSnake рисует змейку сплошной лентой.
//
// Правила двигают змейку скачками по клеткам, а на экране она ползёт плавно:
// голова рисуется на полпути между прошлой и нынешней клеткой, хвост — тоже.
func (s *play) drawSnake(dst *ebiten.Image) {
	w := s.world
	body, t := w.Snake.Body(), w.Progress()
	col, dark := colSnake, colSnakeDark
	switch {
	case w.State == world.Dying || w.State == world.Over:
		if int(s.time*12)%2 == 0 {
			col = colDanger
		}
	case w.SlowLeft > 0:
		col, dark = engine.RGB(0x6fb8ff), engine.RGB(0x285a94)
	}

	// Собираем ленту. Там, где соседние клетки тела не соприкасаются
	// (портал или край поля), лента рвётся на куски.
	var parts [][]engine.Vec
	head := between(body[0], body[0], 0)
	if body[0].Dist(body[1]) == 1 {
		head = between(body[1], body[0], t)
	}
	part := []engine.Vec{head}
	for i := 1; i < len(body); i++ {
		if body[i-1].Dist(body[i]) != 1 {
			parts = append(parts, part)
			part = nil
		}
		part = append(part, between(body[i], body[i], 0))
	}
	if last := body[len(body)-1]; last.Dist(w.Snake.PrevTail()) == 1 {
		part = append(part, between(w.Snake.PrevTail(), last, t))
	}
	parts = append(parts, part)

	// Сначала тёмный контур, поверх — светлое тело.
	for _, layer := range []struct {
		width float64
		color engineColor
	}{{25, dark}, {19, col}} {
		for _, p := range parts {
			engine.Polyline(dst, p, layer.width, layer.color)
			// Кусок из одной точки линией не нарисуется, поэтому ставим круг.
			engine.Circle(dst, p[0].X, p[0].Y, layer.width/2, layer.color)
		}
	}
	for i := 2; i < len(body); i += 2 { // пятнышки на спине
		v := between(body[i], body[i], 0)
		engine.Circle(dst, v.X, v.Y, 4, engine.WithAlpha(dark, 0.55))
	}
	engine.Circle(dst, head.X, head.Y, 14.5, dark)
	engine.Circle(dst, head.X, head.Y, 12, col)
	d := geom.Point{}.Add(w.Snake.Dir())
	drawEyes(dst, head.X, head.Y, float64(d.X), float64(d.Y))
}

// drawHUD рисует верхнюю панель: счёт, жизни, яблоки, комбо.
func (s *play) drawHUD(dst *ebiten.Image) {
	w := s.world
	engine.Rect(dst, 0, 0, engine.ScreenW, 80, colPanel)

	// Слева: счёт и рекорд.
	engine.Text(dst, "СЧЁТ", fieldX, 20, 15, colDim, engine.AlignLeft)
	engine.Title(dst, strconv.Itoa(w.Score), fieldX, 48, 34, colText, engine.AlignLeft)
	record := max(s.env.Scores.Best(w.Diff.ID), w.Score)
	engine.Text(dst, "РЕКОРД", fieldX+190, 20, 15, colDim, engine.AlignLeft)
	engine.Title(dst, strconv.Itoa(record), fieldX+190, 48, 24, colGold, engine.AlignLeft)

	// В центре: уровень и сколько яблок осталось до выхода.
	const cx, barW = engine.ScreenW / 2, 300.0
	engine.Title(dst, fmt.Sprintf("Уровень %d: %s", w.Level.Number, level.Name(w.Level.Number)), cx, 20, 19, colText, engine.AlignCenter)
	engine.Rect(dst, cx-barW/2, 40, barW, 20, colBack)
	engine.Rect(dst, cx-barW/2, 40, barW*float64(w.Eaten)/float64(w.Level.Target), 20, colAccent)
	label := fmt.Sprintf("Яблоки %d / %d", w.Eaten, w.Level.Target)
	if w.ExitOpen {
		label = "Ползите к выходу!"
	}
	engine.Title(dst, label, cx, 50, 15, colText, engine.AlignCenter)

	// Справа: жизни, время и действующие эффекты.
	right := engine.ScreenW - fieldX
	for i := range w.Lives {
		drawHeart(dst, right-12-float64(i)*28, 24, 1)
	}
	sec := int(w.Time)
	engine.Text(dst, fmt.Sprintf("%s   %d:%02d", w.Diff.Name, sec/60, sec%60), right, 56, 18, colDim, engine.AlignRight)
	if w.Combo > 1 {
		engine.Title(dst, fmt.Sprintf("КОМБО ×%d", w.Combo), 860, 24, 22, colGold, engine.AlignLeft)
		engine.Rect(dst, 860, 40, 130*w.ComboLeft(), 5, colGold)
	}
	if w.SlowLeft > 0 {
		engine.Text(dst, fmt.Sprintf("Замедление %.0f", math.Ceil(w.SlowLeft)), 860, 60, 16, engine.RGB(0x6fb8ff), engine.AlignLeft)
	}
}

// drawOverlay рисует надписи и окна поверх поля.
func (s *play) drawOverlay(dst *ebiten.Image) {
	const cx, cy = engine.ScreenW / 2, fieldY + fieldH/2
	w := s.world
	switch {
	case s.paused:
		engine.Rect(dst, 0, 0, engine.ScreenW, engine.ScreenH, engine.WithAlpha(colBack, 0.7))
		panel(dst, cx-330, 210, 660, 280)
		engine.Title(dst, "Пауза", cx, 260, 40, colAccent, engine.AlignCenter)
		s.pauseMenu.draw(dst)
	case w.State == world.Done:
		panel(dst, cx-260, 230, 520, 290)
		engine.Title(dst, "Уровень пройден!", cx, 280, 38, colGold, engine.AlignCenter)
		engine.Text(dst, fmt.Sprintf("Бонус за время: +%d", w.TimeBonus), cx, 340, 22, colText, engine.AlignCenter)
		engine.Text(dst, fmt.Sprintf("Бонус за жизни: +%d", w.LifeBonus), cx, 374, 22, colText, engine.AlignCenter)
		engine.Title(dst, fmt.Sprintf("Счёт: %d", w.Score), cx, 424, 30, colAccent, engine.AlignCenter)
		engine.Text(dst, "Enter — дальше", cx, 484, 20, colDim, engine.AlignCenter)
	case w.State == world.Ready:
		engine.Title(dst, fmt.Sprintf("Уровень %d", w.Level.Number), cx, cy-70, 54, colText, engine.AlignCenter)
		engine.Title(dst, "Приготовьтесь!", cx, cy-15, 28, colGold, engine.AlignCenter)
	case s.msgLeft > 0:
		engine.Title(dst, s.message, cx, cy-60, 42, engine.WithAlpha(colText, s.msgLeft*2), engine.AlignCenter)
	}
}
