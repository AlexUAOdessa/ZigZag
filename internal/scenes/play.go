package scenes

import (
	"fmt"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"

	"zigzag/internal/config"
	"zigzag/internal/engine"
	"zigzag/internal/geom"
	"zigzag/internal/level"
	"zigzag/internal/world"
)

// play — игровой экран. Правила считает world.World, а этот экран передаёт
// ему нажатия, превращает события в звуки и частицы и показывает паузу.
type play struct {
	env   *Env
	world *world.World
	time  float64 // время для анимаций, идёт и во время отсчёта

	paused    bool
	pauseMenu list

	particles engine.Particles
	shake     float64 // сила тряски экрана в пикселях
	message   string  // крупная надпись: причина гибели и подобное
	msgLeft   float64 // сколько секунд ещё показывать message

	field   *ebiten.Image      // готовая картинка неподвижной части уровня
	portals map[geom.Point]int // клетка портала → номер пары (для цвета)
}

// newGame начинает новую игру с уровня number.
func newGame(env *Env, number int) engine.Scene {
	return newPlay(env, number, env.Cfg.Difficulty().Lives, 0)
}

// newPlay открывает уровень number с заданным запасом жизней и очками.
func newPlay(env *Env, number, lives, score int) engine.Scene {
	s := &play{env: env, world: world.New(number, env.Cfg.Difficulty(), lives, score, env.Rng)}
	s.pauseMenu = list{y: 330, step: 54, items: []item{
		{label: fixed("Продолжить"), act: func() { s.paused = false }},
		{label: fixed("Начать уровень заново (счёт обнулится)"), act: func() { env.App.Go(newGame(env, number)) }},
		{label: fixed("Закончить игру"), act: s.gameOver},
	}}
	s.prepareField()
	return s
}

// gameOver показывает итог игры и ввод имени для таблицы рекордов.
func (s *play) gameOver() {
	s.env.App.Go(newResult(s.env, s.world.Score, s.world.Level.Number, false))
}

func (s *play) Update() {
	keys := s.env.Cfg.Keys
	pauseKey := engine.Cancel() || inpututil.IsKeyJustPressed(keys[config.ActPause])
	if s.paused {
		if pauseKey {
			s.paused = false
			return
		}
		s.pauseMenu.update(s.env)
		return
	}

	switch s.world.State {
	case world.Done:
		s.animate()
		if engine.Confirm() || inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
			s.nextLevel()
		}
		return
	case world.Over:
		s.gameOver()
		return
	}

	// Пауза включается и сама, когда игрок переключился в другое окно.
	if pauseKey || !ebiten.IsFocused() {
		s.paused, s.pauseMenu.sel = true, 0
		return
	}
	s.steer()
	for _, e := range s.world.Update(engine.DT) {
		s.react(e)
	}
	s.animate()
}

// steer передаёт нажатия клавиш змейке.
func (s *play) steer() {
	keys := s.env.Cfg.Keys
	for _, c := range []struct {
		act config.Action
		dir geom.Dir
	}{
		{config.ActUp, geom.Up}, {config.ActDown, geom.Down},
		{config.ActLeft, geom.Left}, {config.ActRight, geom.Right},
	} {
		if inpututil.IsKeyJustPressed(keys[c.act]) {
			s.world.Turn(c.dir)
		}
	}
	s.world.Boost = ebiten.IsKeyPressed(keys[config.ActBoost])
}

// animate продвигает всё, что не влияет на правила: частицы, тряску, надписи.
func (s *play) animate() {
	s.time += engine.DT
	s.particles.Update()
	s.shake *= 0.9
	s.msgLeft -= engine.DT
}

// react озвучивает и показывает событие игрового мира.
func (s *play) react(e world.Event) {
	x, y := center(e.Pos)
	switch e.Kind {
	case world.EvEat:
		col, sound := colGold, engine.SndBonus
		if e.Item == world.Apple {
			col, sound = colDanger, engine.SndEat
		}
		label := fmt.Sprintf("+%d", e.Points)
		if e.Item == world.Heart {
			label = "+1 жизнь"
		}
		s.particles.Burst(x, y, 16, col)
		s.particles.Popup(x, y-12, label, colText)
		s.env.Audio.Play(sound)
	case world.EvPoison:
		s.particles.Burst(x, y, 24, engine.RGB(0xb5309b))
		s.particles.Popup(x, y-12, "Яд!", colDanger)
		s.shake = 5
		s.env.Audio.Play(engine.SndPoison)
	case world.EvTeleport:
		s.particles.Burst(x, y, 20, portalColors[s.portals[e.Pos]%len(portalColors)])
		s.env.Audio.Play(engine.SndPortal)
	case world.EvCrash:
		s.particles.Burst(x, y, 60, colSnake)
		s.shake = 14
		s.message, s.msgLeft = e.Text, 1.2
		s.env.Audio.Play(engine.SndCrash)
	case world.EvExitOpen:
		s.particles.Burst(x, y, 40, colAccent)
		s.message, s.msgLeft = "Выход открыт!", 1.5
		s.env.Audio.Play(engine.SndExit)
	case world.EvDone:
		s.particles.Burst(x, y, 80, colGold)
		s.msgLeft = 0
		s.env.Audio.Play(engine.SndWin)
		// Прогресс сохраняем сразу, а не при переходе: игрок может закрыть окно.
		s.env.Cfg.Unlock(s.world.Level.Number + 1)
		s.env.SaveConfig()
	}
}

// nextLevel открывает следующий уровень, а после последнего — экран победы.
func (s *play) nextLevel() {
	w := s.world
	if w.Level.Number == level.Count {
		s.env.App.Go(newResult(s.env, w.Score, w.Level.Number, true))
		return
	}
	s.env.App.Go(newPlay(s.env, w.Level.Number+1, w.Lives, w.Score))
}
