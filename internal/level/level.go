// Package level строит игровые поля для всех 50 уровней.
//
// Уровни не хранятся в файлах, а вычисляются: номер уровня определяет
// рисунок стен (файл layouts.go) и набор помех (файл build.go). Генератор
// случайных чисел получает номер уровня как «зерно», поэтому один и тот же
// уровень всегда выглядит одинаково.
//
// 50 уровней разбиты на 5 глав по 10. Помехи появляются постепенно:
//
//	со 2-го  — стены
//	с 6-го   — болото (замедляет)
//	с 11-го  — патрули (движущиеся пилы)
//	с 16-го  — лёд (на нём нельзя поворачивать)
//	с 21-го  — порталы
//	с 26-го  — лазерные ворота (открываются и закрываются)
//	с 31-го  — ядовитые грибы (их раскладывает пакет world)
package level

import (
	"fmt"
	"math"

	"zigzag/internal/geom"
)

const (
	// Count — количество уровней в игре.
	Count = 50
	// PerChapter — количество уровней в одной главе.
	PerChapter = 10
	// W и H — размеры поля в клетках.
	W, H = 40, 20
)

// Tile — вид клетки поля.
type Tile uint8

// Виды клеток.
const (
	Floor  Tile = iota // обычный пол
	Wall               // стена, смертельна
	Mud                // болото, замедляет
	Ice                // лёд, не даёт повернуть
	Portal             // портал, переносит к парному
	Gate               // лазерные ворота, периодически смертельны
)

// GateState — состояние лазерных ворот.
type GateState int

// Состояния ворот.
const (
	GateOpen    GateState = iota // проход свободен
	GateWarning                  // свободен, но вот-вот закроется
	GateClosed                   // смертельны
)

// GateLine — ряд клеток, которые открываются и закрываются одновременно.
type GateLine struct {
	Cells  []geom.Point
	Period float64 // длительность полного цикла, секунды
	Phase  float64 // сдвиг цикла, чтобы ворота работали вразнобой
}

// State возвращает состояние ворот в момент времени t (секунды от начала уровня).
func (g *GateLine) State(t float64) GateState {
	switch part := math.Mod(t+g.Phase, g.Period) / g.Period; {
	case part < 0.50:
		return GateOpen
	case part < 0.68:
		return GateWarning
	default:
		return GateClosed
	}
}

// Patrol — прямой маршрут, по которому туда и обратно ходит пила.
type Patrol struct {
	From geom.Point // начало маршрута
	Dir  geom.Dir   // куда ведёт маршрут от начала
	Len  int        // длина маршрута в клетках
	Step float64    // время одного шага, секунды
}

// Level — готовое описание уровня. После создания не изменяется.
type Level struct {
	Number  int
	Target  int     // сколько яблок нужно съесть, чтобы открылся выход
	ParTime float64 // за сколько секунд пройти уровень, чтобы получить бонус
	Speed   float64 // множитель времени шага: чем меньше, тем быстрее
	Poison  int     // сколько ядовитых грибов может быть на поле сразу

	Patrols []Patrol
	Gates   []GateLine

	tiles   [H][W]Tile
	portals map[geom.Point]geom.Point // портал → парный ему портал
	gateAt  map[geom.Point]int        // клетка → номер ворот в Gates
}

// At возвращает вид клетки. Всё, что за пределами поля, считается стеной.
func (l *Level) At(p geom.Point) Tile {
	if !Inside(p) {
		return Wall
	}
	return l.tiles[p.Y][p.X]
}

// PortalPair возвращает второй конец портала.
func (l *Level) PortalPair(p geom.Point) geom.Point { return l.portals[p] }

// GateState возвращает состояние ворот в клетке p в момент t.
func (l *Level) GateState(p geom.Point, t float64) GateState {
	return l.Gates[l.gateAt[p]].State(t)
}

// Inside сообщает, лежит ли клетка внутри поля.
func Inside(p geom.Point) bool { return p.X >= 0 && p.Y >= 0 && p.X < W && p.Y < H }

// Start возвращает стартовую клетку головы и направление змейки.
func Start() (geom.Point, geom.Dir) { return geom.Point{X: 6, Y: H / 2}, geom.Right }

// Reserved сообщает, входит ли клетка в зону старта. Там не бывает помех:
// игрок должен успеть осмотреться.
func Reserved(p geom.Point) bool {
	s, _ := Start()
	return p.X >= 1 && p.X <= s.X+8 && p.Y >= s.Y-1 && p.Y <= s.Y+1
}

// Chapter возвращает номер главы (с нуля) для номера уровня (с единицы).
func Chapter(number int) int { return (number - 1) / PerChapter }

// ChapterNames — названия глав.
var ChapterNames = [Count / PerChapter]string{"Сад", "Болото", "Ледник", "Фабрика", "Бездна"}

// Name возвращает полное название уровня, например «Сад — Четыре столпа».
func Name(number int) string {
	return fmt.Sprintf("%s — %s", ChapterNames[Chapter(number)], layouts[(number-1)%PerChapter].name)
}
