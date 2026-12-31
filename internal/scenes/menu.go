package scenes

import (
	"fmt"

	"github.com/hajimehoshi/ebiten/v2"

	"zigzag/internal/difficulty"
	"zigzag/internal/engine"
)

// menu — главное меню.
type menu struct {
	env  *Env
	list list
	time float64
}

// NewMenu создаёт главное меню — первый экран игры.
func NewMenu(env *Env) engine.Scene {
	m := &menu{env: env}
	m.list = list{y: 262, step: 54, items: []item{
		{label: func() string {
			if n := env.Cfg.MaxLevel(); n > 1 {
				return fmt.Sprintf("Продолжить с уровня %d", n)
			}
			return "Играть"
		}, act: func() { env.App.Go(newGame(env, env.Cfg.MaxLevel())) }},
		{label: fixed("Выбор уровня"), act: func() { env.App.Go(newLevels(env)) }},
		{label: func() string { return "Сложность: " + env.Cfg.Difficulty().Name }, adjust: func(dx int) { changeDifficulty(env, dx) }},
		{label: fixed("Таблица рекордов"), act: func() { env.App.Go(newRecords(env, -1)) }},
		{label: fixed("Настройки"), act: func() { env.App.Go(newSettings(env)) }},
		{label: fixed("Как играть"), act: func() { env.App.Go(newHelp(env)) }},
		{label: fixed("Выход"), act: env.App.Quit},
	}}
	return m
}

// changeDifficulty листает сложности по кругу и запоминает выбор.
func changeDifficulty(env *Env, dx int) {
	n := len(difficulty.All)
	env.Cfg.DiffID = difficulty.All[(difficulty.Index(env.Cfg.DiffID)+dx+n)%n].ID
	env.SaveConfig()
}

func (m *menu) Update() {
	m.time += engine.DT
	m.list.update(m.env)
}

func (m *menu) Draw(dst *ebiten.Image) {
	drawBackdrop(dst, m.time)
	drawLogo(dst, m.time)
	m.list.draw(dst)
	diff := m.env.Cfg.Difficulty()
	engine.Text(dst, diff.Name+": "+diff.Hint, engine.ScreenW/2, 640, 18, colGold, engine.AlignCenter)
	engine.Text(dst, "↑ ↓ — выбор   ← → — изменить   Enter — подтвердить   F11 — во весь экран",
		engine.ScreenW/2, engine.ScreenH-26, 18, colDim, engine.AlignCenter)
}
