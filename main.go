// Команда zigzag — учебная игра по мотивам классической «Змейки» (Питона).
//
// Файл main.go только собирает игру из готовых частей: открывает сохранения,
// создаёт звук и движок и запускает главное меню. Правила игры находятся
// в пакете internal/world, уровни — в internal/level, экраны — в
// internal/scenes. Подробнее: docs/ARCHITECTURE.md.
package main

import (
	_ "embed" // включает директиву go:embed
	"log"
	"math/rand/v2"

	"github.com/hajimehoshi/ebiten/v2"

	"zigzag/internal/config"
	"zigzag/internal/engine"
	"zigzag/internal/scenes"
	"zigzag/internal/scores"
	"zigzag/internal/storage"
)

// iconPNG — иконка игры. Директива go:embed вкладывает файл в программу при сборке.
//
//go:embed assets/icon.png
var iconPNG []byte

func main() {
	store, err := storage.Open()
	if err != nil {
		log.Fatal("не удалось открыть папку сохранений: ", err)
	}
	// Повреждённые сохранения — не повод не запускать игру: пакеты сами
	// возвращают значения по умолчанию, а нам остаётся сообщить об ошибке.
	cfg, err := config.Load(store)
	if err != nil {
		log.Println("настройки сброшены:", err)
	}
	table, err := scores.Load(store)
	if err != nil {
		log.Println("таблица рекордов сброшена:", err)
	}

	env := &scenes.Env{
		Cfg:    cfg,
		Scores: table,
		Audio:  engine.NewAudio(cfg.Sound, cfg.Music),
		Rng:    rand.New(rand.NewPCG(rand.Uint64(), rand.Uint64())),
	}
	env.App = engine.NewApp(env.ToggleFullscreen)
	if err := engine.SetIcon(iconPNG); err != nil {
		log.Println("иконка окна не установлена:", err)
	}
	ebiten.SetFullscreen(cfg.Fullscreen)
	if err := env.App.Run("Зигзаг", scenes.NewMenu(env)); err != nil {
		log.Fatal(err)
	}
}
