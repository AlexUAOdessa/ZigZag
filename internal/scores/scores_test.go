package scores

import (
	"testing"

	"zigzag/internal/storage"
)

// Проверяем порядок, ограничение длины и то, что таблица переживает перезапуск.
func TestAddAndReload(t *testing.T) {
	st, err := storage.OpenDir(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	tab, _ := Load(st)
	for i := 1; i <= 12; i++ {
		if pos, err := tab.Add("easy", Entry{Score: i * 10}); pos != 0 || err != nil {
			t.Fatalf("новый рекорд должен быть первым: %d, %v", pos, err)
		}
	}
	if tab.Qualifies("easy", 30) || !tab.Qualifies("easy", 31) || !tab.Qualifies("hard", 1) || tab.Qualifies("hard", 0) {
		t.Fatal("Qualifies ошибается на границе")
	}
	// Равный счёт встаёт ниже более раннего.
	if pos, _ := tab.Add("easy", Entry{Score: 120}); pos != 1 {
		t.Fatalf("место при равенстве: %d", pos)
	}
	again, err := Load(st)
	if err != nil || len(again.List("easy")) != Max || again.Best("easy") != 120 {
		t.Fatalf("после перезагрузки: %v %v", again.lists, err)
	}
}
