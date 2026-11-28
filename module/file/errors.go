package file

import "github.com/webnice/dic"

// Коды ошибок.
const (
	eReadDir      uint8 = iota + 1 // 001
	eRemoveDir                     // 002
	eOpenFile                      // 003
	eCopySelf                      // 004
	eCreateFile                    // 005
	eCopyData                      // 006
	eReadData                      // 007
	eReadFile                      // 008
	eFileStat                      // 009
	eSizeMismatch                  // 010
)

// Текстовые значения кодов ошибок на основном языке приложения.
const (
	cReadDir      = "Чтение директории %q прервано ошибкой: %s."
	cRemoveDir    = "Удаление директории %q прервано ошибкой: %s."
	cOpenFile     = "Открытие файла %q прервано ошибкой: %s."
	cCopySelf     = "Копирование файла %q в самого себя невозможно."
	cCreateFile   = "Создание файла %q прервано ошибкой: %s."
	cCopyData     = "Копирование данных из файла %q в файл %q завершилось ошибкой: %s."
	cReadData     = "Чтение данных прервано ошибкой: %s."
	cReadFile     = "Чтение файла %q прервано ошибкой: %s."
	cFileStat     = "Получение атрибутов файла %q прервано ошибкой: %s."
	cSizeMismatch = "Считан файл размером %d байт, ожидался размер %d байт."
)

// Error Справочник всех ошибок известного состояния, которые может вернуть приложение или функция.
type Error struct {
	dic.Errors

	// ReadDir Чтение директории ... прервано ошибкой: ....
	ReadDir dic.IError

	// RemoveDir Удаление директории ... прервано ошибкой: ....
	RemoveDir dic.IError

	// OpenFile Открытие файла ... прервано ошибкой: ....
	OpenFile dic.IError

	// CopySelf Копирование файла ... в самого себя невозможно.
	CopySelf dic.IError

	// CreateFile Создание файла ... прервано ошибкой: ....
	CreateFile dic.IError

	// CopyData Копирование данных из файла ... в файл ... завершилось ошибкой: ....
	CopyData dic.IError

	// ReadData Чтение данных прервано ошибкой: ....
	ReadData dic.IError

	// ReadFile Чтение файла ... прервано ошибкой: ....
	ReadFile dic.IError

	// FileStat Получение атрибутов файла ... прервано ошибкой: ....
	FileStat dic.IError

	// SizeMismatch Считан файл размером ... байт, ожидался размер ... байт.
	SizeMismatch dic.IError
}

var (
	errSingleton = &Error{
		Errors:       dic.Error(),
		ReadDir:      dic.NewError(cReadDir, "директория", "причина").CodeU8().Set(eReadDir),
		RemoveDir:    dic.NewError(cRemoveDir, "директория", "причина").CodeU8().Set(eRemoveDir),
		OpenFile:     dic.NewError(cOpenFile, "файл", "причина").CodeU8().Set(eOpenFile),
		CopySelf:     dic.NewError(cCopySelf, "файл").CodeU8().Set(eCopySelf),
		CreateFile:   dic.NewError(cCreateFile, "файл", "причина").CodeU8().Set(eCreateFile),
		CopyData:     dic.NewError(cCopyData, "источник", "приёмник", "причина").CodeU8().Set(eCopyData),
		ReadData:     dic.NewError(cReadData, "причина").CodeU8().Set(eReadData),
		ReadFile:     dic.NewError(cReadFile, "файл", "причина").CodeU8().Set(eReadFile),
		FileStat:     dic.NewError(cFileStat, "файл", "причина").CodeU8().Set(eFileStat),
		SizeMismatch: dic.NewError(cSizeMismatch, "считанный размер", "ожидаемый размер").CodeU8().Set(eSizeMismatch),
	}

	// Errors Справочник ошибок.
	Errors = func() *Error { return errSingleton }
)
