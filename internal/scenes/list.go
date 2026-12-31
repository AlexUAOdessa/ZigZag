package scenes

import (
	"github.com/hajimehoshi/ebiten/v2"

	"zigzag/internal/engine"
)

// item — пункт меню. Подпись задана функцией, потому что может меняться
// («Музыка: 4» → «Музыка: 5»).
type item struct {
	label  func() string
	act    func()       // Enter или щелчок мышью; может быть nil
	adjust func(dx int) // стрелки влево и вправо; может быть nil
}

// fixed возвращает функцию-подпись, которая всегда даёт одну и ту же строку.
func fixed(s string) func() string { return func() string { return s } }

// list — вертикальное меню с управлением клавиатурой и мышью.
type list struct {
	items []item
	sel   int     // выбранный пункт
	y     float64 // середина первого пункта
	step  float64 // расстояние между пунктами
	mouse engine.Mouse
}

const listWidth = 560

// update обрабатывает ввод.
func (l *list) update(env *Env) {
	l.mouse.Update()
	dx, dy := engine.MenuMove()
	if dy != 0 {
		l.sel = (l.sel + dy + len(l.items)) % len(l.items)
		env.Audio.Play(engine.SndMove)
	}
	clicked := false
	for i := range l.items {
		if l.mouse.In((engine.ScreenW-listWidth)/2, l.y+(float64(i)-0.5)*l.step, listWidth, l.step) {
			if l.mouse.Moved || l.mouse.Clicked {
				l.sel = i
			}
			clicked = l.mouse.Clicked
		}
	}
	it := l.items[l.sel]
	if clicked && it.act == nil {
		dx = 1 // у пункта-переключателя щелчок листает значение вперёд
	}
	switch {
	case dx != 0 && it.adjust != nil:
		it.adjust(dx)
		env.Audio.Play(engine.SndMove)
	case (clicked || engine.Confirm()) && it.act != nil:
		env.Audio.Play(engine.SndSelect)
		it.act()
	}
}

// draw рисует пункты, выделяя выбранный.
func (l *list) draw(dst *ebiten.Image) {
	for i, it := range l.items {
		y := l.y + float64(i)*l.step
		label, col := it.label(), colDim
		if i == l.sel {
			col = colText
			engine.Rect(dst, (engine.ScreenW-listWidth)/2, y-l.step*0.45, listWidth, l.step*0.9, engine.WithAlpha(colAccent, 0.16))
			engine.Rect(dst, (engine.ScreenW-listWidth)/2, y-l.step*0.45, 5, l.step*0.9, colAccent)
			if it.adjust != nil {
				label = "◄  " + label + "  ►"
			}
		}
		engine.Text(dst, label, engine.ScreenW/2, y, l.step*0.52, col, engine.AlignCenter)
	}
}
