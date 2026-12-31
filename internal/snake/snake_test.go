package snake

import (
	"testing"

	"zigzag/internal/geom"
)

func TestTurnCannotReverse(t *testing.T) {
	s := New(geom.Point{X: 10, Y: 10}, geom.Right)
	s.Turn(geom.Left) // разворот на месте запрещён
	if d := s.NextDir(); d != geom.Right {
		t.Fatalf("развернулась на месте: %v", d)
	}
	// Быстрое «вверх, влево» — это два последовательных поворота.
	s.Turn(geom.Up)
	s.Turn(geom.Left)
	if a, b := s.NextDir(), s.NextDir(); a != geom.Up || b != geom.Left {
		t.Fatalf("очередь поворотов: %v %v", a, b)
	}
}

func TestGrowShrinkAndBite(t *testing.T) {
	s := New(geom.Point{X: 10, Y: 10}, geom.Right)
	tail := s.Body()[s.Len()-1]
	if s.Bites(tail) {
		t.Fatal("хвост уходит, укуса быть не должно")
	}
	s.Grow(2)
	if !s.Bites(tail) {
		t.Fatal("при росте хвост остаётся на месте")
	}
	for range 3 {
		s.Move(s.Head().Add(geom.Right))
	}
	if s.Len() != StartLen+2 || s.Head() != (geom.Point{X: 13, Y: 10}) || s.Body()[5] != (geom.Point{X: 8, Y: 10}) {
		t.Fatalf("тело после роста: %v", s.Body())
	}
	if !s.Shrink(3) || s.Shrink(1) || s.Len() != MinLen {
		t.Fatalf("укорачивание: %d", s.Len())
	}
}
