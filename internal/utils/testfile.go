package utils

import (
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// TestDataPath возвращает путь к файлу в каталоге testdata, который лежит рядом
// с вызвавшим её тестом. Путь считается от файла вызова, а не от internal/utils,
// поэтому перенос пакета utils или каталога tests не ломает сценарии.
func TestDataPath(filename string) string {
	return testDataPathFromCaller(filename)
}

// MustTestPhoto возвращает путь к тестовой картинке из testdata рядом с вызвавшим тестом.
// Если файла нет — создаёт временный PNG и регистрирует его удаление через t.Cleanup.
// Убирает дублирование подготовки фото в SetupSuite разных сьютов.
func MustTestPhoto(t *testing.T, filename string) string {
	t.Helper()

	path := testDataPathFromCaller(filename)
	if _, err := os.Stat(path); err == nil {
		return path
	}

	tmp := CreateTempPNG(strings.TrimSuffix(filename, filepath.Ext(filename)))
	t.Cleanup(func() { _ = os.Remove(tmp) })
	return tmp
}

// CreateTempFile создаёт временный файл по шаблону pattern с содержимым content
// и регистрирует его удаление через t.Cleanup. Нужен для негативных кейсов,
// например для файла с недопустимым расширением.
func CreateTempFile(t *testing.T, pattern, content string) string {
	t.Helper()

	f, err := os.CreateTemp("", pattern)
	if err != nil {
		panic("не удалось создать временный файл: " + err.Error())
	}
	if _, err := f.WriteString(content); err != nil {
		panic("не удалось записать временный файл: " + err.Error())
	}
	if err := f.Close(); err != nil {
		panic("не удалось закрыть временный файл: " + err.Error())
	}

	t.Cleanup(func() { _ = os.Remove(f.Name()) })
	return f.Name()
}

// CreateTempPNG создаёт временный PNG-файл с заданным именем и возвращает путь к нему.
// Используется как fallback, если рядом со сценарием нет готового фото.
func CreateTempPNG(name string) string {
	img := image.NewRGBA(image.Rect(0, 0, 10, 10))
	for x := 0; x < 10; x++ {
		for y := 0; y < 10; y++ {
			img.Set(x, y, color.RGBA{R: 255, A: 255})
		}
	}

	tmpFile, err := os.CreateTemp("", name+"_*.png")
	if err != nil {
		panic("не удалось создать временный файл: " + err.Error())
	}
	defer tmpFile.Close()

	if err := png.Encode(tmpFile, img); err != nil {
		panic("не удалось закодировать PNG: " + err.Error())
	}

	return tmpFile.Name()
}

// testDataPathFromCaller вычисляет путь к testdata от файла вызова.
// skip=2 пропускает сам хелпер и экспортированную обёртку, попадая в файл сценария.
func testDataPathFromCaller(filename string) string {
	_, file, _, ok := runtime.Caller(2)
	if !ok {
		panic("utils: не удалось определить файл вызова для поиска testdata")
	}
	return filepath.Join(filepath.Dir(file), "testdata", filename)
}
