package config

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"

	"zigzag/internal/storage"
)

func TestBindSwapsAndPersists(t *testing.T) {
	st, _ := storage.OpenDir(t.TempDir())
	c, err := Load(st)
	if err != nil {
		t.Fatal(err)
	}
	c.Bind(ActUp, ebiten.KeyW)
	c.Bind(ActDown, ebiten.KeyW) // занята — действия меняются клавишами
	c.Unlock(7)
	c.Unlock(3) // прогресс не должен уменьшаться
	if err := c.Save(); err != nil {
		t.Fatal(err)
	}
	c, err = Load(st)
	if err != nil || c.Keys[ActDown] != ebiten.KeyW || c.Keys[ActUp] != ebiten.KeyArrowDown || c.MaxLevel() != 7 {
		t.Fatalf("после загрузки: %+v %v", c, err)
	}
}

func TestBrokenFileFallsBackToDefaults(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, fileName), []byte(`{"sound": 3, "music": "громко"`), 0o644)
	st, _ := storage.OpenDir(dir)
	c, err := Load(st)
	if err == nil || c.Sound != 7 || c.Keys[ActUp] != ebiten.KeyArrowUp {
		t.Fatalf("ожидались настройки по умолчанию и ошибка: %+v %v", c, err)
	}
	if _, err := os.Stat(filepath.Join(dir, fileName+".bad")); err != nil {
		t.Fatal("испорченный файл не сохранён:", err)
	}
}
