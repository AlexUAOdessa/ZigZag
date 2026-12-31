// Package engine — небольшой игровой движок поверх библиотеки Ebitengine.
//
// Здесь собрано всё, что НЕ относится к правилам змейки и пригодится в любой
// другой игре:
//
//	engine.go    — окно, главный цикл и переключение сцен
//	input.go     — клавиатура и мышь для меню
//	draw.go      — цвета, фигуры и текст
//	particles.go — частицы и всплывающие надписи
//	icon.go      — иконка окна
//	audio.go     — громкость, эффекты и музыка
//	synth.go     — синтез звуков (игре не нужны звуковые файлы)
//
// Ebitengine сам вызывает методы App: Update — ровно 60 раз в секунду,
// Draw — на каждый кадр монитора. Вся логика живёт в Update, а Draw только
// рисует и ничего не меняет.
package engine

import (
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

const (
	// ScreenW и ScreenH — логический размер экрана. Настоящее окно может быть
	// любым: Ebitengine растянет картинку с сохранением пропорций.
	ScreenW, ScreenH = 1280, 720
	// DT — длительность одного вызова Update в секундах.
	DT = 1.0 / 60

	fadeStep = DT / 0.18 // затемнение и проявление длятся по 0,18 с
)

// Scene — один экран игры: меню, уровень, таблица рекордов…
type Scene interface {
	Update()
	Draw(screen *ebiten.Image)
}

// App — приложение. Реализует интерфейс ebiten.Game.
type App struct {
	scene Scene
	next  Scene   // сцена, которая появится после затемнения
	fade  float64 // 0 — экран виден полностью, 1 — чёрный
	quit  bool
	onF11 func() // вызывается при нажатии F11
}

// NewApp создаёт приложение. onFullscreen вызывается, когда игрок нажал F11.
func NewApp(onFullscreen func()) *App { return &App{onF11: onFullscreen} }

// Run открывает окно и запускает игру с первой сцены.
// Возвращается, когда игрок закрыл окно или вызван Quit.
func (a *App) Run(title string, first Scene) error {
	a.scene, a.fade = first, 1
	ebiten.SetWindowTitle(title)
	ebiten.SetWindowSize(ScreenW, ScreenH)
	ebiten.SetWindowResizingMode(ebiten.WindowResizingModeEnabled)
	return ebiten.RunGame(a)
}

// Go переключает на другую сцену с плавным затемнением.
func (a *App) Go(s Scene) { a.next = s }

// Quit завершает игру.
func (a *App) Quit() { a.quit = true }

// Update вызывается движком 60 раз в секунду.
func (a *App) Update() error {
	if a.quit {
		return ebiten.Termination // особая «ошибка»: штатное завершение
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyF11) {
		a.onF11()
	}
	if a.next != nil {
		// Пока экран темнеет, старая сцена заморожена: случайное второе
		// нажатие не запустит переход дважды.
		if a.fade += fadeStep; a.fade >= 1 {
			a.fade, a.scene, a.next = 1, a.next, nil
		}
		return nil
	}
	a.fade = max(a.fade-fadeStep, 0)
	a.scene.Update()
	return nil
}

// Draw рисует текущую сцену и поверх неё затемнение перехода.
func (a *App) Draw(screen *ebiten.Image) {
	a.scene.Draw(screen)
	if a.fade > 0 {
		Rect(screen, 0, 0, ScreenW, ScreenH, WithAlpha(color.NRGBA{A: 255}, a.fade))
	}
}

// Layout сообщает Ebitengine логический размер экрана.
func (a *App) Layout(int, int) (int, int) { return ScreenW, ScreenH }
