package level

import (
	"math/rand/v2"

	"zigzag/internal/geom"
)

// builder собирает уровень по шагам. После каждой поставленной преграды он
// проверяет, что поле осталось «честным» (см. fair), и отменяет неудачные ходы.
type builder struct {
	*Level
	rng *rand.Rand
}

// Build строит уровень с номером number от 1 до Count.
// Один и тот же номер всегда даёт один и тот же уровень.
func Build(number int) *Level {
	number = min(max(number, 1), Count)
	ch := Chapter(number)
	b := &builder{
		Level: &Level{
			Number:  number,
			Target:  5 + number/4,
			Speed:   1 - 0.35*float64(number-1)/float64(Count-1),
			portals: map[geom.Point]geom.Point{},
			gateAt:  map[geom.Point]int{},
		},
		rng: rand.New(rand.NewPCG(2024, uint64(number))),
	}
	b.ParTime = float64(b.Target * 9)
	if number >= 31 {
		b.Poison = 1 + (number-31)/7
	}

	// Порядок важен: сначала крупный рисунок стен, затем всё, что должно
	// вписаться в оставшееся место.
	layouts[(number-1)%PerChapter].draw(func(x, y int) { b.block(Wall, mirrored(x, y)) }, ch)
	b.scatterWalls(ch * 2)
	if number >= 26 {
		b.addGates(2 + (number-26)/8)
	}
	if number >= 21 {
		b.addPortals(1 + (number-21)/12)
	}
	if number >= 16 {
		b.addIce(2 + (number-16)/12)
	}
	if number >= 6 {
		b.addMud(2 + (number-6)/12)
	}
	if number >= 11 {
		b.addPatrols(1+(number-11)/8, 0.24-0.002*float64(number))
	}
	return b.Level
}

// block превращает клетки в преграду вида t. Клетки вне поля, на границе,
// в зоне старта и уже занятые пропускаются. Если после этого поле перестало
// быть честным, всё отменяется и возвращается false.
func (b *builder) block(t Tile, cells []geom.Point) bool {
	var done []geom.Point
	for _, p := range cells {
		inner := p.X >= 1 && p.Y >= 1 && p.X < W-1 && p.Y < H-1
		if inner && !Reserved(p) && b.At(p) == Floor {
			b.set(p, t)
			done = append(done, p)
		}
	}
	if len(done) > 0 && b.fair() {
		return true
	}
	for _, p := range done {
		b.set(p, Floor)
	}
	return false
}

func (b *builder) set(p geom.Point, t Tile) { b.tiles[p.Y][p.X] = t }

// scatterWalls разбрасывает n групп одиночных симметричных камней.
func (b *builder) scatterWalls(n int) {
	for range n {
		b.block(Wall, mirrored(1+b.rng.IntN(W/2-1), 1+b.rng.IntN(H/2-1)))
	}
}

// addGates ставит до n ворот. Лучшее место для них — проём между двумя
// стенами, поэтому сначала собираем все такие проёмы шириной 2–5 клеток.
func (b *builder) addGates(n int) {
	var gaps [][]geom.Point
	for y := range H {
		for x := range W {
			p := geom.Point{X: x, Y: y}
			if b.At(p) != Wall {
				continue
			}
			for _, d := range []geom.Dir{geom.Right, geom.Down} {
				var run []geom.Point
				q := p.Add(d)
				for ; b.At(q) == Floor && !Reserved(q) && len(run) <= 5; q = q.Add(d) {
					run = append(run, q)
				}
				// Inside отсекает «стену» за границей поля.
				if len(run) >= 2 && len(run) <= 5 && Inside(q) && b.At(q) == Wall {
					gaps = append(gaps, run)
				}
			}
		}
	}
	b.rng.Shuffle(len(gaps), func(i, j int) { gaps[i], gaps[j] = gaps[j], gaps[i] })
	for _, cells := range gaps {
		if len(b.Gates) == n {
			return
		}
		// Проёмы могут пересекаться: занятый другими воротами пропускаем.
		if !b.all(cells, Floor) || !b.block(Gate, cells) {
			continue
		}
		for _, p := range cells {
			b.gateAt[p] = len(b.Gates)
		}
		b.Gates = append(b.Gates, GateLine{
			Cells: cells, Period: 5 + 2*b.rng.Float64(), Phase: 7 * b.rng.Float64(),
		})
	}
}

// addPortals ставит n пар порталов. Вокруг каждого портала должно быть
// свободно, чтобы змейка, выйдя из него в любую сторону, не разбилась сразу.
func (b *builder) addPortals(n int) {
	for range n {
		var pair []geom.Point
		for try := 0; try < 500 && len(pair) < 2; try++ {
			p := b.randomCell()
			if !b.all(rect(geom.Point{X: p.X - 1, Y: p.Y - 1}, 3), Floor) || Reserved(p) {
				continue
			}
			if len(pair) == 1 && p.Dist(pair[0]) < W/2 {
				continue // порталы рядом друг с другом бесполезны
			}
			pair = append(pair, p)
		}
		if len(pair) == 2 && b.block(Portal, pair) {
			b.portals[pair[0]], b.portals[pair[1]] = pair[1], pair[0]
		}
	}
}

// addIce кладёт n квадратов льда. Вокруг льда остаётся кольцо обычного пола:
// съехав с него, игрок всегда успевает повернуть. На тесных уровнях большой
// квадрат не помещается, поэтому размер постепенно уменьшается с 3×3 до 1×1.
func (b *builder) addIce(n int) {
	for size := 3; size >= 1; size-- {
		for try := 0; try < 500 && n > 0; try++ {
			c := b.randomCell()
			cells := rect(c, size)
			ring := rect(geom.Point{X: c.X - 1, Y: c.Y - 1}, size+2)
			if b.all(ring, Floor) && !anyReserved(cells) && b.block(Ice, cells) {
				n--
			}
		}
	}
}

// addMud разливает n луж болота. Лужа обтекает стены: в квадрате 4×4
// заболачивается только свободный пол, но не меньше шести клеток.
func (b *builder) addMud(n int) {
	for try := 0; try < 500 && n > 0; try++ {
		var cells []geom.Point
		for _, p := range rect(b.randomCell(), 4) {
			if b.At(p) == Floor && !Reserved(p) {
				cells = append(cells, p)
			}
		}
		if len(cells) >= 6 {
			for _, p := range cells {
				b.set(p, Mud) // проверка fair не нужна: болото проходимо
			}
			n--
		}
	}
}

// addPatrols прокладывает n маршрутов пил по прямым участкам пола.
func (b *builder) addPatrols(n int, step float64) {
	used := map[geom.Point]bool{}
	for try := 0; try < 1000 && n > 0; try++ {
		from, dir := b.randomCell(), geom.Right
		if b.rng.IntN(2) == 0 {
			dir = geom.Down
		}
		length := 0
		for p := from; length < 12 && b.At(p) == Floor && !Reserved(p) && !used[p]; p = p.Add(dir) {
			length++
		}
		if length < 6 {
			continue
		}
		for p, i := from, 0; i < length; p, i = p.Add(dir), i+1 {
			used[p] = true
		}
		b.Patrols = append(b.Patrols, Patrol{From: from, Dir: dir, Len: length, Step: step})
		n--
	}
}

func (b *builder) randomCell() geom.Point {
	return geom.Point{X: b.rng.IntN(W), Y: b.rng.IntN(H)}
}

// all сообщает, все ли клетки имеют вид t.
func (b *builder) all(cells []geom.Point, t Tile) bool {
	for _, p := range cells {
		if b.At(p) != t {
			return false
		}
	}
	return true
}

func anyReserved(cells []geom.Point) bool {
	for _, p := range cells {
		if Reserved(p) {
			return true
		}
	}
	return false
}

// rect возвращает клетки квадрата size×size с левым верхним углом c.
func rect(c geom.Point, size int) []geom.Point {
	var out []geom.Point
	for y := range size {
		for x := range size {
			out = append(out, geom.Point{X: c.X + x, Y: c.Y + y})
		}
	}
	return out
}

// fair проверяет, что поле проходимо и в нём нет тупиков.
//
// Змейка не умеет разворачиваться на месте, поэтому простой связности мало:
// комната с единственным входом шириной в клетку стала бы ловушкой. Нужно,
// чтобы НИ ОДНА клетка не была «бутылочным горлышком», без которого поле
// распадается на части. В теории графов такие клетки называются точками
// сочленения, а ищет их за один обход в глубину алгоритм Тарьяна:
//
//	order[p] — порядковый номер, под которым обход посетил клетку p;
//	low      — наименьший номер, до которого можно дойти из поддерева p,
//	           не возвращаясь через p.
//
// Если из поддерева соседа нельзя подняться выше p, то p — точка сочленения.
//
// Проходимыми считаются только пол и болото. Лёд, порталы и ворота
// приравнены к стенам, то есть уровень можно пройти, ни разу их не коснувшись.
func (l *Level) fair() bool {
	var order [H][W]int
	counter, ok := 0, true
	var visit func(p, parent geom.Point) int
	visit = func(p, parent geom.Point) int {
		counter++
		order[p.Y][p.X] = counter
		low := counter
		children := 0
		for _, d := range geom.Dirs {
			q := p.Add(d)
			if q == parent || !l.Safe(q) {
				continue
			}
			if seen := order[q.Y][q.X]; seen > 0 {
				low = min(low, seen)
				continue
			}
			children++
			lowQ := visit(q, p)
			low = min(low, lowQ)
			// У корня обхода (parent == p) правило другое: он плох,
			// только если из него выросло больше одного поддерева.
			if parent != p && lowQ >= order[p.Y][p.X] {
				ok = false
			}
		}
		if parent == p && children > 1 {
			ok = false
		}
		return low
	}
	start, _ := Start()
	visit(start, start)
	if !ok {
		return false
	}
	// Связность: обход должен был посетить каждую безопасную клетку.
	for y := range H {
		for x := range W {
			if l.Safe(geom.Point{X: x, Y: y}) && order[y][x] == 0 {
				return false
			}
		}
	}
	return true
}

// Safe сообщает, что клетка — обычный пол или болото: там можно
// двигаться без особых правил и там появляются предметы.
func (l *Level) Safe(p geom.Point) bool {
	t := l.At(p)
	return t == Floor || t == Mud
}
