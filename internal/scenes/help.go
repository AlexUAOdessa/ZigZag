package scenes

import (
	"fmt"

	"github.com/hajimehoshi/ebiten/v2"

	"zigzag/internal/config"
	"zigzag/internal/engine"
	"zigzag/internal/level"
	"zigzag/internal/world"
)

// help — экран с правилами. Значки рисуются теми же функциями, что и в игре.
type help struct {
	env  *Env
	time float64
}

func newHelp(env *Env) engine.Scene { return &help{env: env} }

func (s *help) Update() {
	s.time += engine.DT
	if engine.Cancel() || engine.Confirm() {
		s.env.App.Go(NewMenu(s.env))
	}
}

func (s *help) Draw(dst *ebiten.Image) {
	drawBackdrop(dst, s.time)
	drawHeader(dst, "Как играть", "Esc — назад")
	engine.Text(dst, "Съешьте нужное число яблок — откроется выход. Доползите до него, чтобы попасть на следующий уровень.",
		engine.ScreenW/2, 112, 20, colText, engine.AlignCenter)

	type row struct {
		icon func(x, y float64)
		text string
	}
	icon := func(k world.ItemKind) func(x, y float64) {
		return func(x, y float64) { drawItem(dst, k, x, y, s.time) }
	}
	column := func(x float64, title string, rows []row) {
		panel(dst, x, 145, 570, 440)
		engine.Title(dst, title, x+285, 172, 24, colGold, engine.AlignCenter)
		for i, r := range rows {
			y := 218 + float64(i)*51
			r.icon(x+36, y)
			engine.Text(dst, r.text, x+68, y, 18, colText, engine.AlignLeft)
		}
	}
	tile := func(t level.Tile) func(x, y float64) {
		return func(x, y float64) { drawTile(dst, t, x-cell/2, y-cell/2, themes[0]) }
	}
	column(55, "Предметы", []row{
		{icon(world.Apple), "Яблоко: очки и рост. Ешьте подряд — комбо до ×5"},
		{icon(world.Gold), "Звезда: много очков, но скоро исчезнет"},
		{icon(world.Slow), "Часы: на время замедляют змейку"},
		{icon(world.Scissors), "Ножницы: укорачивают хвост"},
		{icon(world.Heart), "Сердце: дополнительная жизнь"},
		{icon(world.Poison), "Мухомор: укорачивает; короткую змейку убьёт"},
		{func(x, y float64) { drawExit(dst, x, y, s.time) }, "Выход: открывается, когда съедены все яблоки"},
	})
	column(655, "Помехи", []row{
		{tile(level.Wall), "Стена: столкновение отнимает жизнь"},
		{tile(level.Mud), "Болото (с 6 уровня): замедляет"},
		{func(x, y float64) { drawSaw(dst, x, y, s.time) }, "Пила (с 11 уровня): ходит туда и обратно"},
		{tile(level.Ice), "Лёд (с 16 уровня): на нём нельзя повернуть"},
		{func(x, y float64) { drawPortal(dst, x, y, s.time, 0) }, "Портал (с 21 уровня): переносит к парному"},
		{func(x, y float64) {
			drawGate(dst, engine.Vec{X: x - 4, Y: y}, engine.Vec{X: x + 4, Y: y}, level.GateClosed, s.time)
		}, "Лазер (с 26 уровня): мигает — скоро закроется"},
		{icon(world.Poison), "Мухоморы вырастают с 31 уровня"},
	})
	k := s.env.Cfg.Keys
	engine.Text(dst, fmt.Sprintf("Управление:  %s  %s  %s  %s     Ускорение: %s     Пауза: %s или Esc",
		keyName(k[config.ActUp]), keyName(k[config.ActDown]), keyName(k[config.ActLeft]), keyName(k[config.ActRight]),
		keyName(k[config.ActBoost]), keyName(k[config.ActPause])), engine.ScreenW/2, 625, 20, colAccent, engine.AlignCenter)
}
