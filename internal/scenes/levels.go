package scenes

import (
	"fmt"
	"strconv"

	"github.com/hajimehoshi/ebiten/v2"

	"zigzag/internal/engine"
	"zigzag/internal/geom"
	"zigzag/internal/level"
)

// levels — экран выбора уровня: таблица 10×5, где строка — глава.
type levels struct {
	env     *Env
	sel     int          // выбранный уровень, с единицы
	preview *level.Level // карта выбранного уровня
	mouse   engine.Mouse
	time    float64
}

// Расположение таблицы уровней на экране.
const (
	gridX, gridY = 250.0, 118.0
	cellW, cellH = 88.0, 62.0
)

func newLevels(env *Env) engine.Scene {
	s := &levels{env: env}
	s.choose(env.Cfg.MaxLevel())
	return s
}

func (s *levels) choose(n int) {
	s.sel = n
	s.preview = level.Build(n)
}

func (s *levels) Update() {
	s.time += engine.DT
	if engine.Cancel() {
		s.env.App.Go(NewMenu(s.env))
		return
	}
	dx, dy := engine.MenuMove()
	if n := s.sel + dx + dy*level.PerChapter; n != s.sel && n >= 1 && n <= level.Count {
		s.choose(n)
		s.env.Audio.Play(engine.SndMove)
	}
	s.mouse.Update()
	start := engine.Confirm()
	for n := 1; n <= level.Count; n++ {
		x, y := cellPos(n)
		if s.mouse.In(x, y, cellW, cellH) {
			if (s.mouse.Moved || s.mouse.Clicked) && n != s.sel {
				s.choose(n)
			}
			start = start || s.mouse.Clicked
		}
	}
	if start && s.sel <= s.env.Cfg.MaxLevel() {
		s.env.Audio.Play(engine.SndSelect)
		s.env.App.Go(newGame(s.env, s.sel))
	}
}

// cellPos возвращает левый верхний угол клетки уровня n.
func cellPos(n int) (x, y float64) {
	return gridX + float64((n-1)%level.PerChapter)*cellW, gridY + float64(level.Chapter(n))*cellH
}

func (s *levels) Draw(dst *ebiten.Image) {
	drawBackdrop(dst, s.time)
	drawHeader(dst, "Выбор уровня", "Стрелки — выбор   Enter — играть   Esc — назад")
	opened := s.env.Cfg.MaxLevel()
	for ch, name := range level.ChapterNames {
		engine.Title(dst, name, gridX-24, gridY+(float64(ch)+0.45)*cellH, 24, themes[ch].wall, engine.AlignRight)
	}
	for n := 1; n <= level.Count; n++ {
		x, y := cellPos(n)
		col, back := colText, engine.Mix(colPanel, themes[level.Chapter(n)].wall, 0.35)
		if n > opened { // уровень ещё закрыт
			col, back = engine.WithAlpha(colDim, 0.5), engine.WithAlpha(colPanel, 0.7)
		}
		engine.Rect(dst, x, y, cellW-8, cellH-8, back)
		if n == s.sel {
			engine.Frame(dst, x, y, cellW-8, cellH-8, 3, colGold)
		}
		engine.Title(dst, strconv.Itoa(n), x+(cellW-8)/2, y+(cellH-8)/2, 24, col, engine.AlignCenter)
	}

	// Внизу: карта выбранного уровня и сведения о нём.
	const px, py, size = 250.0, 450.0, 10.0
	drawMiniMap(dst, s.preview, px, py, size)
	x := px + level.W*size + 40
	engine.Title(dst, fmt.Sprintf("Уровень %d", s.sel), x, py+18, 30, colText, engine.AlignLeft)
	engine.Text(dst, level.Name(s.sel), x, py+56, 20, colDim, engine.AlignLeft)
	engine.Text(dst, fmt.Sprintf("Яблок до выхода: %d", s.preview.Target), x, py+92, 20, colText, engine.AlignLeft)
	engine.Text(dst, fmt.Sprintf("Пил: %d   Ворот: %d   Ядовитых грибов: %d",
		len(s.preview.Patrols), len(s.preview.Gates), s.preview.Poison), x, py+122, 20, colText, engine.AlignLeft)
	engine.Text(dst, "Сложность: "+s.env.Cfg.Difficulty().Name, x, py+152, 20, colGold, engine.AlignLeft)
	if s.sel > opened {
		engine.Text(dst, fmt.Sprintf("Закрыт: сначала пройдите уровень %d", s.sel-1), x, py+186, 20, colDanger, engine.AlignLeft)
	}
}

// drawMiniMap рисует уменьшенную карту уровня.
func drawMiniMap(dst *ebiten.Image, l *level.Level, x, y, size float64) {
	th := themes[level.Chapter(l.Number)]
	engine.Rect(dst, x, y, level.W*size, level.H*size, th.floor)
	colors := map[level.Tile]engineColor{
		level.Wall: th.wall, level.Mud: colMud, level.Ice: colIce, level.Portal: portalColors[0], level.Gate: colDanger,
	}
	for cy := range level.H {
		for cx := range level.W {
			if c, ok := colors[l.At(geom.Point{X: cx, Y: cy})]; ok {
				engine.Rect(dst, x+float64(cx)*size, y+float64(cy)*size, size, size, c)
			}
		}
	}
	engine.Frame(dst, x, y, level.W*size, level.H*size, 2, engine.WithAlpha(colText, 0.5))
}
