package world

import (
	"math/rand/v2"
	"testing"

	"zigzag/internal/difficulty"
	"zigzag/internal/geom"
	"zigzag/internal/level"
)

const dt = 1.0 / 60

func newWorld(n int, diff string) *World {
	w := New(n, difficulty.All[difficulty.Index(diff)], 3, 0, rand.New(rand.NewPCG(1, 2)))
	w.State = Running
	return w
}

// runUntil крутит мир, пока не выполнится условие (но не дольше 60 секунд игры).
func runUntil(t *testing.T, w *World, cond func() bool) {
	t.Helper()
	for range 60 * 60 {
		if cond() {
			return
		}
		w.Update(dt)
	}
	t.Fatalf("условие не наступило, состояние %v, голова %v", w.State, w.Snake.Head())
}

func TestEdgeKillsOrWraps(t *testing.T) {
	w := newWorld(1, "normal")
	runUntil(t, w, func() bool { return w.State == Dying })
	if w.Lives != 2 || w.Snake.Head().X != level.W-1 {
		t.Fatalf("жизни %d, голова %v", w.Lives, w.Snake.Head())
	}
	runUntil(t, w, func() bool { return w.State == Running }) // возрождение

	w = newWorld(1, "easy")
	runUntil(t, w, func() bool { return w.Snake.Head().X == level.W-1 })
	runUntil(t, w, func() bool { return w.Snake.Head().X == 0 })
	if w.State != Running {
		t.Fatal("на лёгкой сложности край должен быть прозрачным")
	}
}

func TestLastLifeEndsGame(t *testing.T) {
	w := newWorld(1, "normal")
	w.Lives = 1
	runUntil(t, w, func() bool { return w.State == Over })
}

// Яблоко → рост, очки, комбо; последнее яблоко открывает выход; выход завершает уровень.
func TestEatExitAndBonus(t *testing.T) {
	w := newWorld(1, "easy")
	for i := range w.Level.Target {
		w.Items = []Item{{Kind: Apple, Pos: w.Snake.Head().Add(geom.Right).Wrap(level.W, level.H)}}
		runUntil(t, w, func() bool { return w.Eaten == i+1 })
	}
	if !w.ExitOpen || w.Combo != maxCombo || w.Score != 11*(1+2+3+4+5) {
		t.Fatalf("выход %v, комбо %d, очки %d", w.ExitOpen, w.Combo, w.Score)
	}
	before := w.Score
	w.Items = nil
	w.Exit = w.Snake.Head().Add(geom.Right).Wrap(level.W, level.H)
	runUntil(t, w, func() bool { return w.State == Done })
	if w.TimeBonus <= 0 || w.LifeBonus <= 0 || w.Score != before+w.TimeBonus+w.LifeBonus {
		t.Fatalf("бонусы: %d %d", w.TimeBonus, w.LifeBonus)
	}
}

func TestPoison(t *testing.T) {
	w := newWorld(1, "easy") // начальная длина 4: яд её не пережить
	w.Items = append(w.Items, Item{Kind: Poison, Pos: w.Snake.Head().Add(geom.Right), TTL: 99})
	runUntil(t, w, func() bool { return w.State == Dying })
}

// findTile возвращает клетку вида tile, слева от которой обычный пол.
func findTile(t *testing.T, w *World, tile level.Tile) geom.Point {
	t.Helper()
	for y := range level.H {
		for x := 1; x < level.W; x++ {
			p := geom.Point{X: x, Y: y}
			if w.Level.At(p) == tile && w.Level.At(p.Add(geom.Left)) == level.Floor {
				return p
			}
		}
	}
	t.Fatalf("клетка вида %d не найдена", tile)
	return geom.Point{}
}

// place ставит голову слева от клетки p, лицом к ней, и убирает прочие помехи.
func place(w *World, p geom.Point) {
	w.Patrols, w.Items = nil, nil
	w.Eaten = w.Level.Target // чтобы яблоки не появлялись
	w.Snake.Move(p.Add(geom.Left))
}

func TestPortalMovesHead(t *testing.T) {
	w := newWorld(21, "normal")
	p := findTile(t, w, level.Portal)
	place(w, p)
	w.step()
	if w.Snake.Head() != w.Level.PortalPair(p) || w.State != Running {
		t.Fatalf("голова %v, ждали %v", w.Snake.Head(), w.Level.PortalPair(p))
	}
}

func TestIceBlocksTurn(t *testing.T) {
	w := newWorld(17, "normal")
	p := findTile(t, w, level.Ice)
	place(w, p)
	w.step() // въехали на лёд
	w.Turn(geom.Up)
	y := w.Snake.Head().Y
	for w.Level.At(w.Snake.Head()) == level.Ice {
		w.step()
		if w.Snake.Head().Y != y {
			t.Fatal("на льду удалось повернуть")
		}
	}
	w.step()
	if w.Snake.Head().Y == y {
		t.Fatal("поворот должен выполниться сразу после льда")
	}
}

func TestGateKillsOnlyWhenClosed(t *testing.T) {
	for _, want := range []level.GateState{level.GateOpen, level.GateClosed} {
		w := newWorld(26, "normal")
		p := findTile(t, w, level.Gate)
		place(w, p)
		for w.Level.GateState(p, w.Time) != want {
			w.Time += 0.1
		}
		w.step()
		if dead := w.State == Dying; dead != (want == level.GateClosed) {
			t.Fatalf("ворота в состоянии %v, гибель %v", want, dead)
		}
	}
}

// Случайная игра на всех уровнях и сложностях: ловим паники, зависания
// и нарушение простых правил.
func TestRandomPlay(t *testing.T) {
	rng := rand.New(rand.NewPCG(3, 4))
	for n := 1; n <= level.Count; n++ {
		for _, d := range difficulty.All {
			w := New(n, d, d.Lives, 0, rng)
			for range 60 * 40 {
				if rng.IntN(12) == 0 {
					w.Turn(geom.Dir(rng.IntN(4)))
				}
				w.Boost = rng.IntN(5) == 0
				w.Update(dt)
				if !level.Inside(w.Snake.Head()) || w.Lives < 0 || w.Snake.Len() < 3 {
					t.Fatalf("уровень %d: голова %v, жизни %d", n, w.Snake.Head(), w.Lives)
				}
				if tile := w.Level.At(w.Snake.Head()); tile == level.Wall {
					t.Fatalf("уровень %d: голова в стене", n)
				}
			}
		}
	}
}
