// Package scores хранит таблицу рекордов.
//
// Для каждой сложности ведётся отдельная десятка лучших: сравнивать очки
// «Лёгкой» и «Безумной» сложности было бы нечестно.
package scores

import (
	"slices"
	"time"

	"zigzag/internal/storage"
)

const (
	fileName = "scores.json"
	// Max — сколько лучших результатов хранится для одной сложности.
	Max = 10
)

// Entry — одна строка таблицы рекордов.
type Entry struct {
	Name  string    `json:"name"`
	Score int       `json:"score"`
	Level int       `json:"level"` // уровень, на котором закончилась игра
	Date  time.Time `json:"date"`
}

// Table — таблица рекордов всех сложностей.
type Table struct {
	store *storage.Store
	lists map[string][]Entry // ключ — difficulty.Difficulty.ID
}

// Load читает таблицу. Даже при ошибке возвращается рабочая (пустая) таблица.
func Load(store *storage.Store) (*Table, error) {
	t := &Table{store: store, lists: map[string][]Entry{}}
	var lists map[string][]Entry
	if err := store.Load(fileName, &lists); err != nil {
		return t, err
	}
	// Файл могли править вручную, поэтому порядок и длину проверяем заново.
	for id, list := range lists {
		t.lists[id] = normalize(list)
	}
	return t, nil
}

// List возвращает результаты сложности от лучшего к худшему.
func (t *Table) List(diffID string) []Entry { return t.lists[diffID] }

// Qualifies сообщает, попадает ли счёт в таблицу.
func (t *Table) Qualifies(diffID string, score int) bool {
	list := t.lists[diffID]
	return score > 0 && (len(list) < Max || score > list[len(list)-1].Score)
}

// Best возвращает рекорд сложности (0, если таблица пуста).
func (t *Table) Best(diffID string) int {
	if list := t.lists[diffID]; len(list) > 0 {
		return list[0].Score
	}
	return 0
}

// Add вставляет результат, сохраняет таблицу и возвращает занятое место,
// считая с нуля, или -1, если результат в таблицу не попал.
func (t *Table) Add(diffID string, e Entry) (int, error) {
	if !t.Qualifies(diffID, e.Score) {
		return -1, nil
	}
	list := t.lists[diffID]
	// Ищем первую строку с меньшим счётом. При равенстве очков выше остаётся
	// тот, кто установил рекорд раньше.
	pos := slices.IndexFunc(list, func(x Entry) bool { return x.Score < e.Score })
	if pos < 0 {
		pos = len(list)
	}
	t.lists[diffID] = normalize(slices.Insert(list, pos, e))
	return pos, t.store.Save(fileName, t.lists)
}

// normalize сортирует список по убыванию очков и обрезает до Max строк.
func normalize(list []Entry) []Entry {
	slices.SortStableFunc(list, func(a, b Entry) int { return b.Score - a.Score })
	return list[:min(len(list), Max)]
}
