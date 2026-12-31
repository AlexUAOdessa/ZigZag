package engine

import (
	"image/color"
	"math"
	"math/rand/v2"

	"github.com/hajimehoshi/ebiten/v2"
)

// particle — одна частица: искра (text пуст) или всплывающая надпись.
type particle struct {
	pos, vel   Vec
	life, full float64 // сколько осталось жить и сколько было отпущено, секунды
	size       float64
	color      color.NRGBA
	text       string
}

// Particles — набор частиц одной сцены. Нулевое значение готово к работе.
type Particles struct{ list []particle }

// Burst выбрасывает n искр из точки во все стороны.
func (ps *Particles) Burst(x, y float64, n int, c color.NRGBA) {
	for range n {
		angle := rand.Float64() * 2 * math.Pi
		speed := 40 + rand.Float64()*220
		life := 0.3 + rand.Float64()*0.5
		s, co := math.Sincos(angle)
		ps.list = append(ps.list, particle{
			pos: Vec{x, y}, vel: Vec{co * speed, s * speed},
			life: life, full: life, size: 2 + rand.Float64()*4, color: c,
		})
	}
}

// Popup показывает надпись, которая всплывает вверх и тает.
func (ps *Particles) Popup(x, y float64, s string, c color.NRGBA) {
	ps.list = append(ps.list, particle{
		pos: Vec{x, y}, vel: Vec{0, -45}, life: 1.1, full: 1.1, size: 22, color: c, text: s,
	})
}

// Update двигает частицы и убирает погасшие.
func (ps *Particles) Update() {
	alive := ps.list[:0] // переиспользуем тот же массив, чтобы не выделять память
	for _, p := range ps.list {
		if p.life -= DT; p.life <= 0 {
			continue
		}
		p.pos.X += p.vel.X * DT
		p.pos.Y += p.vel.Y * DT
		if p.text == "" { // искры тормозят о воздух, надписи плывут ровно
			p.vel.X *= 0.95
			p.vel.Y *= 0.95
		}
		alive = append(alive, p)
	}
	ps.list = alive
}

// Draw рисует частицы.
func (ps *Particles) Draw(dst *ebiten.Image) {
	for _, p := range ps.list {
		k := p.life / p.full
		if p.text != "" {
			Title(dst, p.text, p.pos.X, p.pos.Y, p.size, WithAlpha(p.color, k*2), AlignCenter)
		} else {
			Circle(dst, p.pos.X, p.pos.Y, p.size*k, WithAlpha(p.color, k))
		}
	}
}
