// Package world содержит правила игры: движение, столкновения, еду, бонусы,
// подсчёт очков и смену состояний уровня.
//
// Пакет намеренно ничего не знает об экране, клавиатуре и звуке. Он получает
// прошедшее время (Update) и команды поворота (Turn), а наружу отдаёт своё
// состояние и список событий (Event). Рисует и озвучивает события пакет
// scenes. Благодаря этому правила проверяются обычными тестами без окна.
package world

import (
	"math"
	"math/rand/v2"
	"slices"

	"zigzag/internal/difficulty"
	"zigzag/internal/geom"
	"zigzag/internal/level"
	"zigzag/internal/snake"
)

// Константы баланса. Времена — в секундах.
const (
	readyTime  = 1.6  // пауза перед стартом
	dyingTime  = 1.2  // анимация гибели
	comboTime  = 5.0  // за сколько нужно съесть следующее яблоко ради комбо
	maxCombo   = 5    // наибольший множитель комбо
	bonusTTL   = 9.0  // сколько лежит бонус
	poisonTTL  = 14.0 // сколько лежит ядовитый гриб
	poisonWait = 5.0  // как часто вырастают грибы
	slowTime   = 7.0  // сколько действует замедление
	growBy     = 2    // на сколько клеток растём от яблока
	cutBy      = 6    // на сколько клеток укорачивают ножницы
	poisonCut  = 3    // на сколько клеток укорачивает яд

	bonusChance = 0.35 // вероятность бонуса после яблока

	// MaxLives — больше жизней накопить нельзя.
	MaxLives = 9
)

// State — состояние уровня.
type State int

// Состояния уровня. Обычный порядок: Ready → Running → Done.
// При столкновении: Running → Dying → Ready (или Over, если жизни кончились).
const (
	Ready   State = iota // отсчёт перед стартом
	Running              // змейка ползёт
	Dying                // показывается гибель
	Done                 // уровень пройден
	Over                 // жизни кончились
)

// ItemKind — вид предмета на поле.
type ItemKind int

// Предметы.
const (
	Apple    ItemKind = iota // обычная еда, лежит вечно
	Gold                     // золотое яблоко: много очков
	Slow                     // часы: временно замедляют змейку
	Scissors                 // ножницы: укорачивают хвост
	Heart                    // сердце: дополнительная жизнь
	Poison                   // ядовитый гриб
)

// Item — предмет на поле.
type Item struct {
	Kind ItemKind
	Pos  geom.Point
	TTL  float64 // сколько секунд осталось лежать (для Apple не используется)
}

// EventKind — вид события.
type EventKind int

// События, на которые реагируют звук и графика.
const (
	EvEat      EventKind = iota // съеден полезный предмет Item, получены очки Points
	EvPoison                    // съеден яд
	EvTeleport                  // проход через портал
	EvCrash                     // гибель, причина в Text
	EvExitOpen                  // открылся выход
	EvDone                      // уровень пройден
)

// Event — событие, случившееся во время Update.
type Event struct {
	Kind   EventKind
	Pos    geom.Point
	Item   ItemKind
	Points int
	Text   string
}

// Patrol — пила, движущаяся по маршруту level.Patrol.
type Patrol struct {
	route level.Patrol
	index int     // номер клетки маршрута
	step  int     // +1 или −1: в какую сторону идём
	acc   float64 // накопленное время до следующего шага
	Prev  geom.Point
	Pos   geom.Point
}

// Progress возвращает долю пути от Prev к Pos (0…1) для плавной анимации.
func (p *Patrol) Progress() float64 { return min(p.acc/p.route.Step, 1) }

// World — всё состояние идущего уровня.
type World struct {
	Level   *level.Level
	Diff    difficulty.Difficulty
	Snake   *snake.Snake
	Items   []Item
	Patrols []Patrol

	State    State
	Lives    int
	Score    int
	Eaten    int        // сколько яблок съедено на этом уровне
	Exit     geom.Point // клетка выхода, имеет смысл при ExitOpen
	ExitOpen bool
	Combo    int     // текущий множитель, от 1 до maxCombo
	SlowLeft float64 // сколько ещё действует замедление
	Time     float64 // время, проведённое в состоянии Running
	Boost    bool    // игрок удерживает клавишу ускорения

	// Составляющие бонуса за прохождение, заполняются при State == Done.
	TimeBonus, LifeBonus int

	rng         *rand.Rand
	events      []Event
	progress    float64 // какая доля текущего шага змейки пройдена, 0…1
	stateLeft   float64 // остаток времени состояний Ready и Dying
	comboLeft   float64
	poisonTimer float64
}

// New начинает уровень number. Жизни и очки переносятся с прошлого уровня.
func New(number int, d difficulty.Difficulty, lives, score int, rng *rand.Rand) *World {
	w := &World{Level: level.Build(number), Diff: d, Lives: lives, Score: score, rng: rng}
	for _, r := range w.Level.Patrols {
		r.Step /= d.HazardMul // это копия маршрута, сам уровень не меняется
		w.Patrols = append(w.Patrols, Patrol{route: r, step: 1, Pos: r.From, Prev: r.From})
	}
	w.respawn()
	return w
}

// respawn ставит новую змейку на старт. Съеденные яблоки не сбрасываются.
func (w *World) respawn() {
	w.Snake = snake.New(level.Start())
	w.State, w.stateLeft = Ready, readyTime
	w.progress, w.Combo, w.comboLeft, w.SlowLeft = 0, 1, 0, 0
	// Предметы под новой змейкой убираем: яблоко сразу вырастет в другом месте.
	w.Items = slices.DeleteFunc(w.Items, func(it Item) bool { return w.Snake.Occupies(it.Pos) })
	w.ensureApple()
}

// Turn передаёт змейке команду поворота. Во время отсчёта нажатие
// заодно запускает движение, не дожидаясь конца паузы.
func (w *World) Turn(d geom.Dir) {
	switch w.State {
	case Ready:
		w.State = Running
		w.Snake.Turn(d)
	case Running:
		w.Snake.Turn(d)
	}
}

// Interval возвращает длительность текущего шага змейки в секундах с учётом
// сложности, уровня, болота, замедления и ускорения.
func (w *World) Interval() float64 {
	t := w.Diff.Step * w.Level.Speed
	if w.Level.At(w.Snake.Head()) == level.Mud {
		t *= 1.9
	}
	if w.SlowLeft > 0 {
		t *= 1.5
	}
	if w.Boost {
		t *= 0.5
	}
	return t
}

// Progress возвращает долю текущего шага (0…1): насколько голова уже
// переместилась из предыдущей клетки в нынешнюю. Нужно для плавной отрисовки.
func (w *World) Progress() float64 {
	if w.State == Ready {
		return 1
	}
	return min(w.progress, 1)
}

// Countdown возвращает остаток паузы перед стартом.
func (w *World) Countdown() float64 { return w.stateLeft }

// ComboLeft возвращает долю времени (0…1), оставшуюся на продление комбо.
func (w *World) ComboLeft() float64 { return w.comboLeft / comboTime }

// Update продвигает мир на dt секунд и возвращает случившиеся события.
// Возвращённый срез действителен до следующего вызова Update.
func (w *World) Update(dt float64) []Event {
	w.events = w.events[:0]
	switch w.State {
	case Ready:
		if w.stateLeft -= dt; w.stateLeft <= 0 {
			w.State = Running
		}
	case Running:
		w.run(dt)
	case Dying:
		if w.stateLeft -= dt; w.stateLeft <= 0 {
			if w.Lives > 0 {
				w.respawn()
			} else {
				w.State = Over
			}
		}
	}
	return w.events
}

// run — один кадр обычной игры.
func (w *World) run(dt float64) {
	w.Time += dt
	w.SlowLeft = max(w.SlowLeft-dt, 0)
	if w.comboLeft = max(w.comboLeft-dt, 0); w.comboLeft == 0 {
		w.Combo = 1
	}
	w.updateItems(dt)
	w.updatePatrols(dt)

	// Змейка движется шагами: копим долю шага и шагаем, когда набралась
	// единица. Скорость поэтому не зависит от частоты кадров, а смена скорости
	// посреди шага (ускорение) не вызывает рывка на экране.
	if w.State != Running {
		return // змейка попала под пилу
	}
	w.progress += dt / w.Interval()
	for w.State == Running && w.progress >= 1 {
		w.progress--
		w.step()
	}
}

// step — один шаг змейки на соседнюю клетку.
func (w *World) step() {
	head := w.Snake.Head()
	dir := w.Snake.Dir()
	// На льду повороты не выполняются, но остаются в очереди: змейка
	// повернёт, как только съедет на обычный пол.
	if w.Level.At(head) != level.Ice {
		dir = w.Snake.NextDir()
	}
	next := head.Add(dir)

	if !level.Inside(next) {
		if !w.Diff.WrapEdges {
			w.progress = 1
			w.crash("Врезались в край поля")
			return
		}
		next = next.Wrap(level.W, level.H)
	}
	teleported := false
	if w.Level.At(next) == level.Portal {
		// Если выход портала занят телом, портал временно не работает
		// и по нему можно проползти как по полу.
		if pair := w.Level.PortalPair(next); !w.Snake.Occupies(pair) {
			next, teleported = pair, true
		}
	}

	if reason := w.obstacle(next); reason != "" {
		w.progress = 1 // голова замирает там, где была, вплотную к преграде
		w.crash(reason)
		return
	}

	w.Snake.Move(next)
	if teleported {
		w.emit(Event{Kind: EvTeleport, Pos: next})
	}
	w.pickUp(next)
	if w.State == Running && w.ExitOpen && next == w.Exit {
		w.finish()
	}
}

// obstacle объясняет, почему в клетку p нельзя шагнуть.
// Пустая строка означает, что путь свободен.
func (w *World) obstacle(p geom.Point) string {
	switch {
	case w.Level.At(p) == level.Wall:
		return "Врезались в стену"
	case w.Level.At(p) == level.Gate && w.Level.GateState(p, w.Time) == level.GateClosed:
		return "Сгорели в лазерных воротах"
	case w.Snake.Bites(p):
		return "Укусили себя за хвост"
	case w.patrolAt(p):
		return "Налетели на пилу"
	}
	return ""
}

// pickUp подбирает предмет в клетке p, если он там есть.
func (w *World) pickUp(p geom.Point) {
	i := slices.IndexFunc(w.Items, func(it Item) bool { return it.Pos == p })
	if i < 0 {
		return
	}
	kind := w.Items[i].Kind
	w.Items = slices.Delete(w.Items, i, i+1)

	points := 0
	switch kind {
	case Apple:
		// Комбо растёт, если предыдущее яблоко съели недавно.
		if w.comboLeft > 0 {
			w.Combo = min(w.Combo+1, maxCombo)
		}
		w.comboLeft = comboTime
		points = (10 + w.Level.Number) * w.Combo
		w.Eaten++
		w.Snake.Grow(growBy)
		if w.Eaten == w.Level.Target {
			w.openExit()
		} else if w.rng.Float64() < bonusChance {
			w.spawnBonus()
		}
		w.ensureApple()
	case Gold:
		points = 100 + 5*w.Level.Number
	case Slow:
		points = 20
		w.SlowLeft = slowTime
	case Scissors:
		points = 20
		w.Snake.Shrink(cutBy) // короче минимума не станет, это не страшно
	case Heart:
		points = 50
		w.Lives = min(w.Lives+1, MaxLives)
	case Poison:
		w.Combo, w.comboLeft = 1, 0
		if !w.Snake.Shrink(poisonCut) {
			w.crash("Отравились грибом")
			return
		}
		w.emit(Event{Kind: EvPoison, Pos: p})
		return
	}
	w.emit(Event{Kind: EvEat, Pos: p, Item: kind, Points: w.addScore(points)})
}

// addScore начисляет очки с учётом сложности и возвращает итоговую прибавку.
func (w *World) addScore(points int) int {
	points = int(math.Round(float64(points) * w.Diff.ScoreMul))
	w.Score += points
	return points
}

// crash отнимает жизнь и запускает анимацию гибели.
func (w *World) crash(reason string) {
	w.Lives--
	w.State, w.stateLeft = Dying, dyingTime
	w.emit(Event{Kind: EvCrash, Pos: w.Snake.Head(), Text: reason})
}

// finish завершает уровень и начисляет бонусы за скорость и сбережённые жизни.
func (w *World) finish() {
	w.State, w.progress = Done, 1
	w.TimeBonus = w.addScore(int(max(w.Level.ParTime-w.Time, 0)) * 5)
	w.LifeBonus = w.addScore(w.Lives * 25)
	w.emit(Event{Kind: EvDone, Pos: w.Exit})
}

func (w *World) emit(e Event) { w.events = append(w.events, e) }

// ---------------------------------------------------------------------------
// Предметы

// updateItems старит временные предметы и выращивает ядовитые грибы.
func (w *World) updateItems(dt float64) {
	poison := 0
	for i := range w.Items {
		if w.Items[i].Kind != Apple {
			w.Items[i].TTL -= dt
		}
		if w.Items[i].Kind == Poison {
			poison++
		}
	}
	w.Items = slices.DeleteFunc(w.Items, func(it Item) bool { return it.Kind != Apple && it.TTL <= 0 })

	if poison < w.Level.Poison {
		if w.poisonTimer += dt; w.poisonTimer >= poisonWait {
			w.poisonTimer = 0
			w.spawn(Poison, poisonTTL)
		}
	}
	w.ensureApple()
}

// ensureApple следит, чтобы на поле всегда было одно яблоко, пока не
// съедено нужное количество.
func (w *World) ensureApple() {
	hasApple := slices.ContainsFunc(w.Items, func(it Item) bool { return it.Kind == Apple })
	if w.Eaten < w.Level.Target && !hasApple {
		w.spawn(Apple, 0)
	}
}

// spawnBonus кладёт случайный бонус. Чем он ценнее, тем реже выпадает.
func (w *World) spawnBonus() {
	kind := Gold
	switch r := w.rng.Float64(); {
	case r < 0.08:
		kind = Heart
	case r < 0.33:
		kind = Slow
	case r < 0.60:
		kind = Scissors
	}
	w.spawn(kind, bonusTTL)
}

// spawn кладёт предмет в случайную свободную клетку.
func (w *World) spawn(kind ItemKind, ttl float64) {
	if p, ok := w.freeCell(3); ok {
		w.Items = append(w.Items, Item{Kind: kind, Pos: p, TTL: ttl})
	}
}

// openExit открывает выход с уровня в стороне от змейки.
func (w *World) openExit() {
	p, ok := w.freeCell(8)
	if !ok {
		p, _ = w.freeCell(0)
	}
	w.Exit, w.ExitOpen = p, true
	w.emit(Event{Kind: EvExitOpen, Pos: p})
}

// freeCell выбирает случайную безопасную свободную клетку не ближе minDist
// к голове. Второе значение — false, если такой клетки нет.
func (w *World) freeCell(minDist int) (geom.Point, bool) {
	var free []geom.Point
	for y := range level.H {
		for x := range level.W {
			p := geom.Point{X: x, Y: y}
			if w.Level.Safe(p) && !w.Snake.Occupies(p) && p.Dist(w.Snake.Head()) >= minDist &&
				!(w.ExitOpen && p == w.Exit) &&
				!slices.ContainsFunc(w.Items, func(it Item) bool { return it.Pos == p }) {
				free = append(free, p)
			}
		}
	}
	if len(free) == 0 {
		return geom.Point{}, false
	}
	return free[w.rng.IntN(len(free))], true
}

// ---------------------------------------------------------------------------
// Патрули

// updatePatrols двигает пилы. На краю маршрута и перед телом змейки пила
// разворачивается, а касание головы смертельно.
func (w *World) updatePatrols(dt float64) {
	for i := range w.Patrols {
		p := &w.Patrols[i]
		p.acc += dt
		if p.acc < p.route.Step {
			continue
		}
		p.acc -= p.route.Step
		p.Prev = p.Pos
		// Две попытки: вперёд, а если не вышло — развернуться и назад.
		for range 2 {
			next, ok := p.peek()
			if ok && next == w.Snake.Head() {
				w.crash("Попали под пилу")
				return
			}
			if ok && !w.Snake.Occupies(next) {
				p.index += p.step
				p.Pos = next
				break
			}
			p.step = -p.step
		}
	}
}

// peek возвращает следующую клетку маршрута; false — маршрут кончился.
func (p *Patrol) peek() (geom.Point, bool) {
	if i := p.index + p.step; i < 0 || i >= p.route.Len {
		return p.Pos, false
	}
	d := p.route.Dir
	if p.step < 0 {
		d = d.Opposite()
	}
	return p.Pos.Add(d), true
}

func (w *World) patrolAt(pos geom.Point) bool {
	return slices.ContainsFunc(w.Patrols, func(p Patrol) bool { return p.Pos == pos })
}
