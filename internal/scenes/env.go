// Package scenes содержит все экраны игры и связывает правила (world)
// с движком (engine).
//
//	env.go      — общие для всех экранов данные и оформление
//	list.go     — вертикальное меню
//	menu.go     — главное меню
//	levels.go   — выбор уровня
//	settings.go — настройки и назначение клавиш
//	records.go  — таблица рекордов и экран окончания игры
//	help.go     — правила игры
//	play.go     — игровой процесс: ввод, события, пауза
//	playdraw.go — отрисовка уровня
//	sprites.go  — рисунки предметов и помех
package scenes

import (
	"log"
	"math"
	"math/rand/v2"

	"github.com/hajimehoshi/ebiten/v2"

	"zigzag/internal/config"
	"zigzag/internal/engine"
	"zigzag/internal/scores"
)

// Env — общие ресурсы, которые нужны каждому экрану. Передаётся явно,
// поэтому в игре нет глобальных изменяемых переменных.
type Env struct {
	App    *engine.App
	Audio  *engine.Audio
	Cfg    *config.Config
	Scores *scores.Table
	Rng    *rand.Rand
}

// SaveConfig сохраняет настройки. Ошибка записи не должна прерывать игру,
// поэтому она только попадает в журнал.
func (e *Env) SaveConfig() {
	if err := e.Cfg.Save(); err != nil {
		log.Println("настройки не сохранены:", err)
	}
}

// ToggleFullscreen переключает полноэкранный режим и запоминает выбор.
func (e *Env) ToggleFullscreen() {
	e.Cfg.Fullscreen = !e.Cfg.Fullscreen
	ebiten.SetFullscreen(e.Cfg.Fullscreen)
	e.SaveConfig()
}

// Общая палитра интерфейса.
var (
	colBack   = engine.RGB(0x10151f)
	colPanel  = engine.RGB(0x1a2233)
	colText   = engine.RGB(0xdfe6f3)
	colDim    = engine.RGB(0x7d8aa5)
	colAccent = engine.RGB(0x7ddc5a)
	colGold   = engine.RGB(0xffd24a)
	colDanger = engine.RGB(0xff5a5a)
)

// drawBackdrop рисует фон меню: медленно ползущие зигзаги. t — время в секундах.
func drawBackdrop(dst *ebiten.Image, t float64) {
	dst.Fill(colBack)
	for row := range 5 {
		y := 90 + float64(row)*140
		shift := math.Mod(t*(14+6*float64(row)), 160)
		var pts []engine.Vec
		for i := range 20 {
			dy := 30.0
			if i%2 == 0 {
				dy = -30
			}
			pts = append(pts, engine.Vec{X: float64(i)*80 - 160 + shift, Y: y + dy})
		}
		engine.Polyline(dst, pts, 16, engine.WithAlpha(colAccent, 0.05))
	}
}

// drawHeader пишет заголовок экрана, а внизу — подсказку по клавишам.
func drawHeader(dst *ebiten.Image, title, hint string) {
	engine.Title(dst, title, engine.ScreenW/2, 60, 44, colAccent, engine.AlignCenter)
	engine.Text(dst, hint, engine.ScreenW/2, engine.ScreenH-26, 18, colDim, engine.AlignCenter)
}

// panel рисует подложку с рамкой.
func panel(dst *ebiten.Image, x, y, w, h float64) {
	engine.Rect(dst, x, y, w, h, engine.WithAlpha(colPanel, 0.95))
	engine.Frame(dst, x, y, w, h, 2, engine.WithAlpha(colAccent, 0.5))
}
