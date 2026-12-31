package engine

import (
	"bytes"
	"fmt"
	"image"
	"image/png"

	"github.com/hajimehoshi/ebiten/v2"
	"golang.org/x/image/draw"
)

// SetIcon назначает окну иконку из PNG-картинки. Её показывают заголовок окна
// и панель задач — и в Windows, и в Linux.
//
// Иконку самого файла .exe (Проводник, диспетчер задач) эта функция не меняет:
// она хранится в ресурсах программы, см. цель icon в Makefile.
func SetIcon(data []byte) error {
	src, err := png.Decode(bytes.NewReader(data))
	if err != nil {
		return fmt.Errorf("чтение иконки: %w", err)
	}
	// Система выбирает ближайший размер. Готовим несколько сами, потому что
	// качественное уменьшение выглядит лучше системного.
	var icons []image.Image
	for _, size := range []int{16, 24, 32, 48, 64, 256} {
		dst := image.NewRGBA(image.Rect(0, 0, size, size))
		draw.CatmullRom.Scale(dst, dst.Bounds(), src, src.Bounds(), draw.Src, nil)
		icons = append(icons, dst)
	}
	ebiten.SetWindowIcon(icons)
	return nil
}
