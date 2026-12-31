package scenes

import (
	"fmt"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"

	"zigzag/internal/config"
	"zigzag/internal/engine"
)

// settings — экран настроек.
type settings struct {
	env  *Env
	list list
	time float64
}

func newSettings(env *Env) engine.Scene {
	// volume создаёт пункт для громкости, на которую указывает value.
	volume := func(name string, value *int) item {
		return item{
			label: func() string { return fmt.Sprintf("%s: %d", name, *value) },
			adjust: func(dx int) {
				*value = min(max(*value+dx, 0), 10)
				env.Audio.SetVolume(env.Cfg.Sound, env.Cfg.Music)
			},
		}
	}
	toggleFull := func() string {
		if env.Cfg.Fullscreen {
			return "Во весь экран: да"
		}
		return "Во весь экран: нет"
	}
	return &settings{env: env, list: list{y: 220, step: 62, items: []item{
		volume("Громкость звуков", &env.Cfg.Sound),
		volume("Громкость музыки", &env.Cfg.Music),
		{label: toggleFull, adjust: func(int) { env.ToggleFullscreen() }},
		{label: fixed("Клавиши управления"), act: func() { env.SaveConfig(); env.App.Go(newKeys(env)) }},
		{label: fixed("Назад"), act: func() { env.SaveConfig(); env.App.Go(NewMenu(env)) }},
	}}}
}

func (s *settings) Update() {
	s.time += engine.DT
	if engine.Cancel() {
		s.env.SaveConfig()
		s.env.App.Go(NewMenu(s.env))
		return
	}
	s.list.update(s.env)
}

func (s *settings) Draw(dst *ebiten.Image) {
	drawBackdrop(dst, s.time)
	drawHeader(dst, "Настройки", "↑ ↓ — выбор   ← → — изменить   Esc — назад")
	s.list.draw(dst)
}

// keys — экран назначения клавиш.
type keys struct {
	env     *Env
	list    list
	time    float64
	waiting config.Action // действие, для которого ждём клавишу; "" — не ждём
	pressed []ebiten.Key  // буфер, чтобы не выделять память каждый кадр
}

func newKeys(env *Env) engine.Scene {
	s := &keys{env: env, list: list{y: 160, step: 54}}
	for _, a := range config.Actions {
		s.list.items = append(s.list.items, item{
			label: func() string {
				if s.waiting == a.ID {
					return a.Name + ":  нажмите клавишу…"
				}
				return a.Name + ":  " + keyName(env.Cfg.Keys[a.ID])
			},
			act: func() { s.waiting = a.ID },
		})
	}
	s.list.items = append(s.list.items,
		item{label: fixed("Вернуть клавиши по умолчанию"), act: func() {
			env.Cfg.Keys = config.DefaultKeys()
			env.SaveConfig()
		}},
		item{label: fixed("Назад"), act: func() { env.App.Go(newSettings(env)) }},
	)
	return s
}

func (s *keys) Update() {
	s.time += engine.DT
	if s.waiting == "" {
		if engine.Cancel() {
			s.env.App.Go(newSettings(s.env))
			return
		}
		s.list.update(s.env)
		return
	}
	// Ждём клавишу: обычное меню в это время не работает, поэтому назначить
	// можно и стрелки.
	if engine.Cancel() {
		s.waiting = ""
		return
	}
	s.pressed = inpututil.AppendJustPressedKeys(s.pressed[:0])
	for _, k := range s.pressed {
		if config.Bindable(k) {
			s.env.Cfg.Bind(s.waiting, k)
			s.env.SaveConfig()
			s.env.Audio.Play(engine.SndSelect)
			s.waiting = ""
			return
		}
	}
}

func (s *keys) Draw(dst *ebiten.Image) {
	drawBackdrop(dst, s.time)
	hint := "Enter — назначить   Esc — назад   Занятая клавиша поменяется местами с прежней"
	if s.waiting != "" {
		hint = "Нажмите новую клавишу   Esc — отмена   (Enter и F11 назначить нельзя)"
	}
	drawHeader(dst, "Клавиши управления", hint)
	s.list.draw(dst)
}

// keyName возвращает понятное игроку название клавиши.
func keyName(k ebiten.Key) string {
	switch k {
	case ebiten.KeyArrowUp:
		return "↑"
	case ebiten.KeyArrowDown:
		return "↓"
	case ebiten.KeyArrowLeft:
		return "←"
	case ebiten.KeyArrowRight:
		return "→"
	case ebiten.KeySpace:
		return "Пробел"
	}
	return k.String()
}
