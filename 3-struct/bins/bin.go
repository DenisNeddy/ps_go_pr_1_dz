// Пакет bins в котором хранятся структуры и сущности относятся к Bin
// Как я понял bin это некий запрос на определенные действия

package bins

import (
	"time"
)

// Структура bin , экспортируемая , состоит из id. статуса приватности, время создания и имени

// Struct tags - структурные теги нужны чтобы связать поля структуры с полями документа в котором хранить
type Bin struct {
	Id        string    `json:"id" xml:"test"`
	Private   bool      `json:"private"`
	CreatedAt time.Time `json:"createdAt"`
	Name      string    `json:"name"`
}

// reflect позволяет получить доступ к данным нового объекта структуры Bin в поле login в runtime, что позволяет
// совершать определенные манипуляции
// --  field, _ := reflect.TypeOf(newAcc).Elem().FieldByName("login")
// -- fmt.Println(string(field.Tag))

// Структура , которая представляет из себя слайс наших структур Bin
type BinList []Bin

// Функция конструктор, которая создает при инициализации новый экземпляр структуры Bin
func newBin(id string, private bool, name string) *Bin {
	return &Bin{
		Id:        id,
		Private:   private,
		CreatedAt: time.Now(),
		Name:      name,
	}
}

// Функция, которая добавляет новую структуру Bin в список BinList
func (l *BinList) add(bin *Bin) {
	*l = append(*l, *bin)
}

// Метод переводящий структуру в слайс байт возвращающий ее для дальнейшего сохранения в файл используя пользовательскую функцию
// FileToBytes
// func (bin *Bin) ToBytes() ([]byte, error) {
// 	file, err := json.Marshal(bin)

// 	if err != nil {
// 		return nil, err
// 	}

// 	return file, nil
// }
