// Package snake описывает саму змейку: из каких клеток состоит тело,
// как она движется, растёт, укорачивается и запоминает повороты.
//
// Змейка ничего не знает о стенах, еде и очках — этим занимается пакет world.
package snake

import (
	"slices"

	"zigzag/internal/geom"
)

const (
	// StartLen — длина змейки в начале уровня.
	StartLen = 4
	// MinLen — длина, короче которой змейка не живёт.
	MinLen = 3
	// maxQueue — сколько поворотов можно нажать «наперёд». Двух достаточно
	// для быстрого разворота «вверх-влево», а большая очередь ощущалась бы
	// как запаздывание управления.
	maxQueue = 2
)

// Snake — змейка. Создаётся функцией New.
type Snake struct {
	body     []geom.Point // клетки тела; body[0] — голова
	dir      geom.Dir     // направление последнего шага
	queue    []geom.Dir   // нажатые, но ещё не выполненные повороты
	grow     int          // на сколько клеток осталось вырасти
	prevTail geom.Point   // где был хвост до последнего шага (для анимации)
}

// New создаёт змейку с головой в клетке head, смотрящую в сторону dir.
func New(head geom.Point, dir geom.Dir) *Snake {
	s := &Snake{dir: dir}
	p := head
	for range StartLen {
		s.body = append(s.body, p)
		p = p.Add(dir.Opposite())
	}
	s.prevTail = s.body[len(s.body)-1]
	return s
}

// Head возвращает клетку головы.
func (s *Snake) Head() geom.Point { return s.body[0] }

// Body возвращает все клетки от головы к хвосту. Менять срез нельзя.
func (s *Snake) Body() []geom.Point { return s.body }

// Len возвращает текущую длину.
func (s *Snake) Len() int { return len(s.body) }

// Dir возвращает направление последнего шага.
func (s *Snake) Dir() geom.Dir { return s.dir }

// PrevTail возвращает клетку, которую хвост покинул на последнем шаге.
func (s *Snake) PrevTail() geom.Point { return s.prevTail }

// Turn ставит поворот в очередь. Поворот сравнивается с последним в очереди,
// а не с текущим направлением: иначе быстрое нажатие двух клавиш развернуло бы
// змейку прямо в собственную шею.
func (s *Snake) Turn(d geom.Dir) {
	last := s.dir
	if n := len(s.queue); n > 0 {
		last = s.queue[n-1]
	}
	if d == last || d == last.Opposite() || len(s.queue) >= maxQueue {
		return
	}
	s.queue = append(s.queue, d)
}

// NextDir достаёт из очереди следующий поворот и возвращает направление
// предстоящего шага.
func (s *Snake) NextDir() geom.Dir {
	if len(s.queue) > 0 {
		s.dir = s.queue[0]
		s.queue = s.queue[1:]
	}
	return s.dir
}

// Bites сообщает, укусит ли змейка себя, шагнув в клетку p.
// Кончик хвоста не считается: к концу шага он сдвинется и освободит клетку —
// если только змейка в этот момент не растёт.
func (s *Snake) Bites(p geom.Point) bool {
	n := len(s.body)
	if s.grow == 0 {
		n--
	}
	return slices.Contains(s.body[:n], p)
}

// Occupies сообщает, занята ли клетка телом змейки.
func (s *Snake) Occupies(p geom.Point) bool { return slices.Contains(s.body, p) }

// Move переставляет голову в клетку next, а тело подтягивает следом.
func (s *Snake) Move(next geom.Point) {
	last := len(s.body) - 1
	s.prevTail = s.body[last]
	if s.grow > 0 {
		// Растём: хвост остаётся на месте, тело удлиняется на клетку.
		s.grow--
		s.body = append(s.body, geom.Point{})
		last++
	}
	copy(s.body[1:], s.body[:last]) // каждая клетка занимает место предыдущей
	s.body[0] = next
}

// Grow велит змейке вырасти на n клеток в течение следующих шагов.
func (s *Snake) Grow(n int) { s.grow += n }

// Shrink укорачивает змейку на n клеток, но не короче MinLen.
// Возвращает false, если укоротить на все n клеток не удалось.
func (s *Snake) Shrink(n int) bool {
	s.grow = 0
	want := len(s.body) - n
	s.body = s.body[:max(want, MinLen)]
	s.prevTail = s.body[len(s.body)-1]
	return want >= MinLen
}
