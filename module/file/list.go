package file

import (
	"os"
	"path/filepath"
)

// RecursiveFileList Поиск всех файлов начиная от folderPath рекурсивно.
// Возвращается слайс относительных имён файлов.
func (fl *impl) RecursiveFileList(folderPath string) (ret []string, err error) {
	ret, err = fl.recursiveFileListLoop(folderPath, "")

	return
}

// Вариант функции поиска файлов, удобный для рекурсии.
func (fl *impl) recursiveFileListLoop(baseFolderPath, currentFolderPath string) (ret []string, err error) {
	var (
		pf  string
		deo []os.DirEntry
		n   int
		tmp []string
	)

	// Чтение содержимого текущей директории.
	pf = filepath.Join(baseFolderPath, currentFolderPath)
	if deo, err = os.ReadDir(pf); err != nil {
		err = Errors().ReadDir.Bind(pf, err)
		return
	}
	// Обход элементов директории, вложенные директории обрабатываются рекурсией.
	for n = range deo {
		if deo[n].IsDir() {
			tmp, err = fl.recursiveFileListLoop(baseFolderPath, filepath.Join(currentFolderPath, deo[n].Name()))
			if err != nil {
				return
			}
			ret = append(ret, tmp...)
		} else {
			ret = append(ret, filepath.Join(currentFolderPath, deo[n].Name()))
		}
	}

	return
}
