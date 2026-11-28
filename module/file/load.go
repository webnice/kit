package file

import (
	"bytes"
	"io"
	"os"
)

// LoadFile Загрузка файла в память и возврат в виде *bytes.Buffer.
func (fl *impl) LoadFile(filename string) (data *bytes.Buffer, info os.FileInfo, err error) {
	const defaultFileMode = os.FileMode(0755)
	var fh *os.File

	if fh, err = os.OpenFile(filename, os.O_RDONLY, defaultFileMode); err != nil {
		err = Errors().OpenFile.Bind(filename, err)
		return
	}
	defer func() { _ = fh.Close() }()
	if info, err = fh.Stat(); err != nil {
		err = Errors().FileStat.Bind(filename, err)
		return
	}
	// Загрузка содержимого файла в буфер.
	data = new(bytes.Buffer)
	if _, err = io.Copy(data, fh); err != nil {
		err = Errors().ReadFile.Bind(filename, err)
		return
	}

	return
}
