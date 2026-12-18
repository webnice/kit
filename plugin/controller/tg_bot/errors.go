package tg_bot

import "github.com/webnice/dic"

// Константы ошибок.
const (
	cAccessDenied      = "доступ к мини-приложению запрещён" // Ошибка уже вставляется в Русскую пунктуацию.
	cAuthNotConfigured = "Обработчик аутентификации мини-приложения не зарегистрирован."
	cInvalidInitData   = "Данные Mini App телеграм не прошли проверку подлинности."
	cInvalidSession    = "Сессия мини-приложения не найдена или истекла."
)

// Error Структура справочника ошибок.
type Error struct {
	dic.Errors

	// AccessDenied Доступ к мини-приложению запрещён.
	AccessDenied dic.IError

	// AuthNotConfigured Обработчик аутентификации мини-приложения не зарегистрирован.
	AuthNotConfigured dic.IError

	// InvalidInitData Данные Mini App телеграм не прошли проверку подлинности.
	InvalidInitData dic.IError

	// InvalidSession Сессия мини-приложения не найдена или истекла.
	InvalidSession dic.IError
}

// Справочник ошибок пакета.
var errSingleton = &Error{
	Errors:            dic.Error(),
	AccessDenied:      dic.NewError(cAccessDenied),
	AuthNotConfigured: dic.NewError(cAuthNotConfigured),
	InvalidInitData:   dic.NewError(cInvalidInitData),
	InvalidSession:    dic.NewError(cInvalidSession),
}

// Errors Справочник ошибок пакета.
func Errors() *Error { return errSingleton }
