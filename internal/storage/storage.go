// Package storage сохраняет данные игры на диск в формате JSON.
//
// Файлы лежат в папке настроек пользователя:
//
//	Windows: %AppData%\Zigzag
//	Linux:   ~/.config/Zigzag
//
// Пакет не знает, ЧТО он сохраняет: структуру данных определяют пакеты
// config и scores.
package storage

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
)

// Store — папка с файлами сохранений.
type Store struct{ dir string }

// Open открывает (и при необходимости создаёт) папку сохранений игры.
func Open() (*Store, error) {
	base, err := os.UserConfigDir()
	if err != nil {
		return nil, fmt.Errorf("папка настроек пользователя: %w", err)
	}
	return OpenDir(filepath.Join(base, "Zigzag"))
}

// OpenDir открывает хранилище в указанной папке. Полезно для тестов.
func OpenDir(dir string) (*Store, error) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, fmt.Errorf("создание папки сохранений: %w", err)
	}
	return &Store{dir: dir}, nil
}

// Load читает файл name в структуру, на которую указывает v.
//
// Отсутствие файла ошибкой не считается: это просто первый запуск.
// Испорченный файл переименовывается в «имя.bad», чтобы следующее сохранение
// не уничтожило его окончательно. При ошибке содержимое v может быть заполнено
// частично, поэтому вызывающий должен вернуться к значениям по умолчанию.
func (s *Store) Load(name string, v any) error {
	path := filepath.Join(s.dir, name)
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("чтение %s: %w", name, err)
	}
	if err := json.Unmarshal(data, v); err != nil {
		return errors.Join(fmt.Errorf("файл %s испорчен: %w", name, err), os.Rename(path, path+".bad"))
	}
	return nil
}

// Save записывает v в файл name.
//
// Сначала данные пишутся во временный файл, и только потом он заменяет
// настоящий. Если программа упадёт посреди записи, старый файл уцелеет.
func (s *Store) Save(name string, v any) error {
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return fmt.Errorf("подготовка %s: %w", name, err)
	}
	path := filepath.Join(s.dir, name)
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return fmt.Errorf("запись %s: %w", name, err)
	}
	if err := os.Rename(tmp, path); err != nil {
		return fmt.Errorf("замена %s: %w", name, err)
	}
	return nil
}
