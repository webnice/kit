package file

import (
	"os"
	"strings"
)

// New Конструктор объекта сущности пакета, возвращается интерфейс пакета.
//
//goland:noinspection GoUnusedExportedFunction
func New() (ret Interface) {
	ret = new(impl)

	return
}

// GetFilename Выделение из полного пути к файлу, имени файла.
func (fl *impl) GetFilename(filename string) (ret string) {
	var ch []string

	if ch = strings.Split(filename, string(os.PathSeparator)); len(ch) > 0 {
		ret = ch[len(ch)-1]
	}

	return
}
