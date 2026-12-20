package cfg

import (
	"bytes"
	"container/list"
	"errors"
	"fmt"
	"os"
	"reflect"

	kitModuleCfgCpy "github.com/webnice/kit/v5/module/cfg/cpy"
	kitModuleTrace "github.com/webnice/kit/v5/module/trace"
	kitTypes "github.com/webnice/kit/v5/types"
)

// ConfigurationReload Перечитывание файла конфигурации приложения с диска.
//
// До загрузки создаётся снимок текущих значений зарегистрированных сегментов конфигурации. После успешного разбора
// YAML функции обратного вызова вызываются только для сегментов, значения которых изменились. При ошибке чтения
// или разбора файла действующая конфигурация не изменяется и функции обратного вызова не вызываются.
func (essence *gist) ConfigurationReload() (err error) {
	var (
		fileName string
		fi       os.FileInfo
		content  []byte
		snapshot []any
		items    []*configurationItem
		n        int
	)
	essence.parent.reloadMutex.Lock()
	defer essence.parent.reloadMutex.Unlock()
	if fileName = essence.parent.FileConfig(); fileName == "" {
		err = essence.parent.Errors().ConfigurationReloadFileEmpty.Bind()
		return
	}
	// Проверка доступности файла конфигурации.
	if fi, err = os.Stat(fileName); err != nil {
		switch {
		case errors.Is(err, os.ErrNotExist):
			err = essence.parent.Errors().ConfigurationFileNotFound.Bind(fileName, err)
		case errors.Is(err, os.ErrPermission):
			err = essence.parent.Errors().ConfigurationPermissionDenied.Bind(fileName, err)
		default:
			err = essence.parent.Errors().ConfigurationUnexpectedMistakeFileAccess.Bind(fileName, err)
		}
		return
	}
	if fi.IsDir() {
		err = essence.parent.Errors().ConfigurationFileIsDirectory.Bind(fileName)
		return
	}
	if content, err = os.ReadFile(fileName); err != nil {
		err = essence.parent.Errors().ConfigurationFileReadingError.Bind(fileName, err)
		return
	}
	// Создание снимка текущих значений сегментов до перезаписи их новыми данными.
	items = essence.parent.conf.Items
	snapshot = make([]any, len(items))
	for n = range items {
		snapshot[n] = reflect.New(items[n].Type).Interface()
		if err = kitModuleCfgCpy.All(snapshot[n], items[n].Original); err != nil {
			err = essence.parent.Errors().ConfigurationObjectCopy.Bind(items[n].Type.String(), err)
			return
		}
	}
	// Загрузка новой конфигурации из прочитанного файла.
	if err = essence.ConfigurationLoad(bytes.NewBuffer(content)); err != nil {
		return
	}
	// Вызов функций обратного вызова для изменившихся сегментов конфигурации.
	var errs []error
	for n = range items {
		if reflect.DeepEqual(snapshot[n], items[n].Original) {
			continue
		}
		if err = essence.configurationCallSegmentCallbacks(items[n]); err != nil {
			errs = append(errs, err)
		}
	}
	err = errors.Join(errs...)

	return
}

// Вызов подписчиков обратного вызова изменившегося сегмента конфигурации.
func (essence *gist) configurationCallSegmentCallbacks(item *configurationItem) (err error) {
	var (
		callbacks []kitTypes.Callbacker
		elm       *list.Element
		cbItem    *callbackItem
		errs      []error
	)
	essence.parent.conf.callbackMutex.RLock()
	for elm = item.callback.Front(); elm != nil; elm = elm.Next() {
		if cbItem, _ = elm.Value.(*callbackItem); cbItem != nil && cbItem.Item != nil {
			callbacks = append(callbacks, cbItem.Item)
		}
	}
	essence.parent.conf.callbackMutex.RUnlock()
	for _, cb := range callbacks {
		if e := configurationSafeCallCallback(cb); e != nil {
			errs = append(errs, essence.parent.Errors().ConfigurationApplicationObject.Bind(
				fmt.Errorf("сегмент %s: %w", item.Type.String(), e),
			))
		}
	}

	return errors.Join(errs...)
}

// Безопасный вызов функции обратного вызова изменения конфигурации с защитой от паники.
func configurationSafeCallCallback(cb kitTypes.Callbacker) (err error) {
	defer func() {
		if e := recover(); e != nil {
			err = fmt.Errorf("паника: %v\n%s", e, kitModuleTrace.StackShort())
		}
	}()
	cb()

	return
}
