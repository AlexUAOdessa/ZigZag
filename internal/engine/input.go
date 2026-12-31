package engine

import (
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

// Клавиши меню заданы жёстко и не зависят от настроек управления змейкой:
// иначе неудачное назначение могло бы запереть игрока в меню.

// Repeat сообщает о нажатии клавиши с автоповтором при удержании:
// первое срабатывание сразу, затем пауза и частые повторы.
func Repeat(k ebiten.Key) bool {
	const delay, period = 24, 5 // в тиках, один тик — 1/60 с
	d := inpututil.KeyPressDuration(k)
	return d == 1 || d >= delay && (d-delay)%period == 0
}

// MenuMove возвращает сдвиг выделения по осям: −1, 0 или +1.
func MenuMove() (dx, dy int) {
	if Repeat(ebiten.KeyArrowLeft) {
		dx--
	}
	if Repeat(ebiten.KeyArrowRight) {
		dx++
	}
	if Repeat(ebiten.KeyArrowUp) {
		dy--
	}
	if Repeat(ebiten.KeyArrowDown) {
		dy++
	}
	return dx, dy
}

// Confirm — нажат Enter (основной или на цифровом блоке).
func Confirm() bool {
	// Alt+Enter во многих системах — «развернуть окно», не путаем с выбором.
	return !ebiten.IsKeyPressed(ebiten.KeyAlt) &&
		(inpututil.IsKeyJustPressed(ebiten.KeyEnter) || inpututil.IsKeyJustPressed(ebiten.KeyNumpadEnter))
}

// Cancel — нажат Escape.
func Cancel() bool { return inpututil.IsKeyJustPressed(ebiten.KeyEscape) }

// Mouse следит за мышью. Наведение учитывается, только когда мышь двигалась,
// чтобы неподвижный курсор не мешал выбирать пункты клавиатурой.
type Mouse struct {
	X, Y    int
	Moved   bool
	Clicked bool
	ready   bool
}

// Update опрашивает мышь. Вызывать один раз за Update сцены.
func (m *Mouse) Update() {
	x, y := ebiten.CursorPosition()
	m.Moved = m.ready && (x != m.X || y != m.Y)
	m.X, m.Y, m.ready = x, y, true
	m.Clicked = inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft)
}

// In сообщает, находится ли курсор внутри прямоугольника.
func (m *Mouse) In(x, y, w, h float64) bool {
	mx, my := float64(m.X), float64(m.Y)
	return mx >= x && my >= y && mx < x+w && my < y+h
}
