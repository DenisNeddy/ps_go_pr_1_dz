package file

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
)

// Функция чтения файла, которая возвращает срез байтов и ошибку
func Read(name string) ([]byte, error) {
	file, err := os.ReadFile(name)

	if err != nil {
		return nil, errors.New("__не удалось прочесть файл__")
	}

	return file, nil
}

// Функция предикат проверяющая файл являеся он расширения JSON или нет
func isJsonFile(path string) bool {
	return strings.EqualFold(filepath.Ext(path), ".json")
}
