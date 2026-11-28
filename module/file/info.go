package file

import (
	"crypto/sha512"
	"encoding/hex"
	"hash"
	"io"
	"os"
)

// GetInfoSha512 Считывание информации о файле с контрольной суммой.
func (fl *impl) GetInfoSha512(filename string) (inf *InfoSha512, err error) {
	const defaultFileMode = os.FileMode(0755)
	var (
		fh   *os.File
		s512 hash.Hash
		fi   os.FileInfo
	)

	inf = new(InfoSha512)
	if fh, err = os.OpenFile(filename, os.O_RDONLY, defaultFileMode); err != nil {
		err = Errors().OpenFile.Bind(filename, err)
		return
	}
	defer func() { _ = fh.Close() }()
	// Чтение файла с параллельным вычислением контрольной суммы.
	s512 = sha512.New()
	if inf.Size, err = io.Copy(s512, fh); err != nil {
		err = Errors().ReadFile.Bind(filename, err)
		return
	}
	// Сверка объёма прочитанных данных с размером файла из его атрибутов.
	if fi, err = fh.Stat(); err != nil {
		err = Errors().FileStat.Bind(filename, err)
		return
	}
	if inf.Size != fi.Size() {
		err = Errors().SizeMismatch.Bind(inf.Size, fi.Size())
		return
	}
	inf.Sha512, inf.Name = hex.EncodeToString(s512.Sum(nil)[:]), fl.GetFilename(filename)

	return
}
