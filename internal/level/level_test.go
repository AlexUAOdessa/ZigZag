package level

import (
	"reflect"
	"testing"

	"zigzag/internal/geom"
)

// Проверяем каждый из 50 уровней: честность поля, наличие обещанных помех,
// неприкосновенность зоны старта и повторяемость генерации.
func TestAllLevels(t *testing.T) {
	seen := map[[H][W]Tile]int{}
	for n := 1; n <= Count; n++ {
		l := Build(n)
		if !l.fair() {
			t.Errorf("уровень %d: есть тупики или недоступные клетки", n)
		}
		if !reflect.DeepEqual(l, Build(n)) {
			t.Errorf("уровень %d: повторная генерация дала другой результат", n)
		}
		if m, dup := seen[l.tiles]; dup {
			t.Errorf("уровни %d и %d одинаковы", m, n)
		}
		seen[l.tiles] = n

		count := map[Tile]int{}
		for y := range H {
			for x := range W {
				p := geom.Point{X: x, Y: y}
				tile := l.At(p)
				count[tile]++
				if Reserved(p) && tile != Floor {
					t.Errorf("уровень %d: помеха в зоне старта %v", n, p)
				}
				if tile == Portal && l.PortalPair(l.PortalPair(p)) != p {
					t.Errorf("уровень %d: портал %v без пары", n, p)
				}
			}
		}
		for tile, from := range map[Tile]int{Wall: 2, Mud: 6, Ice: 16, Portal: 21, Gate: 26} {
			if (count[tile] > 0) != (n >= from) {
				t.Errorf("уровень %d: клеток вида %d — %d, помеха вводится с уровня %d", n, tile, count[tile], from)
			}
		}
		if (len(l.Patrols) > 0) != (n >= 11) || (l.Poison > 0) != (n >= 31) {
			t.Errorf("уровень %d: патрулей %d, яда %d", n, len(l.Patrols), l.Poison)
		}
	}
}

// fair обязан замечать узкий проход в тупиковую комнату.
func TestFairDetectsTrap(t *testing.T) {
	l := &Level{}
	if !l.fair() {
		t.Fatal("пустое поле должно быть честным")
	}
	for y := range H {
		if y != 5 {
			l.tiles[y][20] = Wall // стена поперёк поля с единственной щелью
		}
	}
	if l.fair() {
		t.Fatal("щель шириной в клетку не замечена")
	}
}
