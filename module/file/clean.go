package file

import (
	"os"
	"path/filepath"
)

// CleanEmptyFolder Удаление пустых директорий.
func (fl *impl) CleanEmptyFolder(folderPath string) (err error) {
	err = fl.cleanEmptyFolderRecursive(folderPath, 0)

	return
}

// Вариант функции удаления пустых директорий, удобный для рекурсии.
func (fl *impl) cleanEmptyFolderRecursive(pt string, level int64) (err error) {
	var (
		deo []os.DirEntry
		n   int
	)

	if deo, err = os.ReadDir(pt); err != nil {
		err = Errors().ReadDir.Bind(pt, err)
		return
	}
	// Удаление пустой директории, корневая директория не удаляется.
	if len(deo) == 0 && level > 0 {
		if err = os.Remove(pt); err != nil {
			err = Errors().RemoveDir.Bind(pt, err)
		}
		return
	}
	// Рекурсивный обход вложенных директорий.
	for n = range deo {
		if deo[n].IsDir() {
			if err = fl.cleanEmptyFolderRecursive(filepath.Join(pt, deo[n].Name()), level+1); err != nil {
				return
			}
		}
	}

	return
}
