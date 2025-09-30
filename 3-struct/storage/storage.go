package storage

import (
	"encoding/json"
	"errors"
	"os"
	"test/struct_project/bins"
)

// Структура хранилища наших bins, свойство каторого является срезом Bin структур

type Storage struct {
	Bins bins.BinList `json:"bins"`
}

// Конструктор - создает (инициализирует) сущность на основе структуры Storage

func NewStorage(bins []bins.Bin) *Storage {
	return &Storage{
		Bins: bins,
	}
}

// Метод хранилища переводит структуру в срез байтов , чтобы далее сохранить в файле под именем, Который принимает данный метот
// как только сериализация проходит успешно используя пакет os сохраняем срез байтов используя имя переданное через параметр
// и добавляем третим параметром статус нужный для корректного сохранения. Метод возвращает ошибку если не удалось сохранить, или
// nil вместо ошибки если все прошло успешно

func (storage *Storage) Save(name string) error {
	file, err := json.Marshal(storage)

	if err != nil {
		return errors.New("Не удалось преобразовать данные")
	}

	// Функция сохраняет данные в файле с нужным именем и возвращает ошибку в зависимости от результата
	// ошибку тут переприсваеваем переменной err, которая была создана выше, но на данный момент ее значение nil
	err = os.WriteFile(name, file, 0644)

	if err != nil {
		return errors.New("Не удалось записать данные")
	}

	return nil
}

// Метод загружает из файла данные и создает из них структуру

func (storage *Storage) Load(name string) error {
	// Читает данные из файла по name и возвращает срез байтов или ошибку
	fileContent, err := os.ReadFile(name)

	if err != nil {
		return errors.New("Не смог прочитать файл")
	}
	// Unmarshal берет срез байтов и на основе его создает структуру, если не получается, то возвращает ошибку
	err = json.Unmarshal(fileContent, &storage)

	if err != nil {
		return errors.New("Не удалось разобрать файл")
	}

	return nil
}
