package level

import "zigzag/internal/geom"

// layout — рисунок стен. Функция put ставит стену в клетку (x, y); все клетки,
// переданные в одном вызове, ставятся вместе или не ставятся вовсе
// (см. builder.wall).
type layout struct {
	name string
	draw func(put func(x, y int), chapter int)
}

// layouts — десять рисунков, по одному на каждый уровень главы.
// Каждый рисунок зависит ещё и от главы: стены становятся длиннее или чаще.
//
// Большинство рисунков описывает только левую верхнюю четверть поля: функция
// put сама отражает клетку по горизонтали и вертикали. Поэтому x здесь
// обычно от 0 до 19, а y — от 0 до 9.
//
// Крайний ряд клеток вдоль границы всегда свободен (за этим следит builder).
var layouts = [PerChapter]layout{
	{"Поляна", func(put func(x, y int), ch int) {
		// В первой главе поле пустое, дальше появляются редкие столбики.
		for i := range ch * 2 {
			put(5+i*4%15, 3+i*3%5)
		}
	}},
	{"Четыре столпа", func(put func(x, y int), ch int) {
		for y := 4; y <= 6; y++ {
			for x := 9; x <= 11+ch; x++ {
				put(x, y)
			}
		}
	}},
	{"Коридоры", func(put func(x, y int), ch int) {
		for x := 6 - ch/2; x <= 15; x++ {
			put(x, 3)
			put(x, 7)
		}
	}},
	{"Частокол", func(put func(x, y int), ch int) {
		gap := 5 - ch/2 // расстояние между столбами
		for x := 4; x < 20; x += gap {
			for y := 2; y <= 6; y++ {
				put(x, y)
			}
		}
	}},
	{"Перекрёсток", func(put func(x, y int), ch int) {
		for x := 8 - ch; x <= 17; x++ {
			put(x, 6)
		}
		for y := 2; y <= 6; y++ {
			put(17, y)
		}
	}},
	{"Скобки", func(put func(x, y int), ch int) {
		for i := range 2 + ch/3 { // вложенные уголки
			x0, y0 := 4+i*4, 2+i*3
			for x := x0; x <= x0+7; x++ {
				put(x, y0)
			}
			for y := y0; y <= 7; y++ {
				put(x0, y)
			}
		}
	}},
	{"Крепость", func(put func(x, y int), ch int) {
		// Стены крепости с широкими воротами по центру каждой стороны.
		for x := 8; x <= 16; x++ {
			put(x, 4)
		}
		for y := 4; y <= 7; y++ {
			put(8, y)
		}
		if ch >= 2 { // внутренний двор
			for x := 13; x <= 17; x++ {
				put(x, 7)
			}
		}
	}},
	{"Стрелы", func(put func(x, y int), ch int) {
		for i := range 6 {
			for start := 5; start <= 13; start += 8 - ch/2 {
				put(start+i, 2+i)
				put(start+i+1, 2+i) // вторая клетка закрывает щель по диагонали
			}
		}
	}},
	{"Шахматы", func(put func(x, y int), ch int) {
		for y := 2; y <= 8; y += 3 {
			for x := 4 + y%2*2; x < 19; x += 4 {
				put(x, y)
				if ch >= 1 {
					put(x+1, y)
				}
			}
		}
	}},
	{"Зигзаг", func(put func(x, y int), ch int) {
		// Чередующиеся «зубья», между которыми приходится петлять.
		for i, x := 0, 4; x < 20; i, x = i+1, x+4 {
			lo, hi := 1, 5
			if i%2 == 1 {
				lo, hi = 4, 8
			}
			for y := lo; y <= hi+ch/4; y++ {
				put(x, y)
			}
		}
	}},
}

// mirrored возвращает клетку и три её отражения относительно центра поля.
func mirrored(x, y int) []geom.Point {
	return []geom.Point{{X: x, Y: y}, {X: W - 1 - x, Y: y}, {X: x, Y: H - 1 - y}, {X: W - 1 - x, Y: H - 1 - y}}
}
