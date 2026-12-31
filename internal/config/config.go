// Package config хранит настройки игрока и его прогресс: клавиши управления,
// громкость, сложность, имя и открытые уровни.
package config

import (
	"github.com/hajimehoshi/ebiten/v2"

	"zigzag/internal/difficulty"
	"zigzag/internal/level"
	"zigzag/internal/storage"
)

const fileName = "config.json"

// Action — действие, которому можно назначить клавишу.
type Action string

// Действия. Строковые значения попадают в файл настроек, менять их нельзя.
const (
	ActUp    Action = "up"
	ActDown  Action = "down"
	ActLeft  Action = "left"
	ActRight Action = "right"
	ActBoost Action = "boost"
	ActPause Action = "pause"
)

// Actions — все действия в порядке показа на экране настройки клавиш.
var Actions = []struct {
	ID   Action
	Name string
}{
	{ActUp, "Вверх"},
	{ActDown, "Вниз"},
	{ActLeft, "Влево"},
	{ActRight, "Вправо"},
	{ActBoost, "Ускорение (удерживать)"},
	{ActPause, "Пауза"},
}

// Config — настройки и прогресс. Поля с тегами json сохраняются в файл.
type Config struct {
	Keys       map[Action]ebiten.Key `json:"keys"`       // клавиши пишутся названиями, например "ArrowUp"
	Sound      int                   `json:"sound"`      // громкость эффектов, 0…10
	Music      int                   `json:"music"`      // громкость музыки, 0…10
	Fullscreen bool                  `json:"fullscreen"` // полноэкранный режим
	DiffID     string                `json:"difficulty"` // выбранная сложность
	PlayerName string                `json:"player"`     // имя, предлагаемое для таблицы рекордов
	Unlocked   map[string]int        `json:"unlocked"`   // сложность → последний открытый уровень

	store *storage.Store
}

// DefaultKeys возвращает управление по умолчанию: клавиши курсора.
func DefaultKeys() map[Action]ebiten.Key {
	return map[Action]ebiten.Key{
		ActUp:    ebiten.KeyArrowUp,
		ActDown:  ebiten.KeyArrowDown,
		ActLeft:  ebiten.KeyArrowLeft,
		ActRight: ebiten.KeyArrowRight,
		ActBoost: ebiten.KeySpace,
		ActPause: ebiten.KeyP,
	}
}

func defaults(store *storage.Store) *Config {
	return &Config{
		Keys: DefaultKeys(), Sound: 7, Music: 4, DiffID: "normal",
		PlayerName: "Игрок", Unlocked: map[string]int{}, store: store,
	}
}

// Load читает настройки. При любой ошибке возвращаются значения по умолчанию
// вместе с самой ошибкой, так что игра может продолжать работу.
func Load(store *storage.Store) (*Config, error) {
	c := defaults(store)
	if err := store.Load(fileName, c); err != nil {
		return defaults(store), err
	}
	c.repair()
	return c, nil
}

// repair исправляет недопустимые значения: файл могли править вручную
// или он остался от другой версии игры.
func (c *Config) repair() {
	c.Sound = min(max(c.Sound, 0), 10)
	c.Music = min(max(c.Music, 0), 10)
	c.DiffID = c.Difficulty().ID
	if c.Unlocked == nil {
		c.Unlocked = map[string]int{}
	}
	// Каждому действию нужна своя клавиша, иначе управление сломается.
	used := map[ebiten.Key]bool{}
	for _, a := range Actions {
		k, ok := c.Keys[a.ID]
		if !ok || used[k] || !Bindable(k) {
			c.Keys = DefaultKeys()
			return
		}
		used[k] = true
	}
}

// Save записывает настройки на диск.
func (c *Config) Save() error { return c.store.Save(fileName, c) }

// Bindable сообщает, можно ли назначить клавишу действию.
// Escape, Enter и F11 заняты: они всегда управляют меню и окном.
// «Общие» Shift, Ctrl, Alt и Meta пропускаем: Ebitengine сообщает о них вместе
// с точной клавишей (например, ShiftLeft), и назначать нужно именно её.
func Bindable(k ebiten.Key) bool {
	switch k {
	case ebiten.KeyEscape, ebiten.KeyEnter, ebiten.KeyNumpadEnter, ebiten.KeyF11,
		ebiten.KeyShift, ebiten.KeyControl, ebiten.KeyAlt, ebiten.KeyMeta:
		return false
	}
	return true
}

// Bind назначает клавишу действию. Если клавиша уже занята другим действием,
// они меняются клавишами: так ни одно действие не останется без кнопки.
func (c *Config) Bind(a Action, k ebiten.Key) {
	for other, key := range c.Keys {
		if key == k {
			c.Keys[other] = c.Keys[a]
		}
	}
	c.Keys[a] = k
}

// Difficulty возвращает выбранную сложность.
func (c *Config) Difficulty() difficulty.Difficulty {
	return difficulty.All[difficulty.Index(c.DiffID)]
}

// MaxLevel возвращает последний открытый уровень для выбранной сложности.
func (c *Config) MaxLevel() int {
	return min(max(c.Unlocked[c.DiffID], 1), level.Count)
}

// Unlock открывает уровень n для выбранной сложности.
func (c *Config) Unlock(n int) {
	c.Unlocked[c.DiffID] = max(c.MaxLevel(), min(n, level.Count))
}
