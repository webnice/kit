package tg_bot

import (
	"context"
	"net/http"
	"sync"
	"time"

	kitModuleCfg "github.com/webnice/kit/v5/module/cfg"
	kitModuleTgBot "github.com/webnice/kit/v5/module/tg_bot"
	kitTypesServer "github.com/webnice/kit/v5/types/server"
	tbaTypes "github.com/webnice/tba/v11/types"
)

const (
	keyToken = "token"

	// Имя cookie и HTTP-заголовка сессионного токена мини-приложения.
	TokenCookieName   = "App-Token"
	TokenHeaderName   = "App-Token"
	TokenHeaderPrefix = "Token "
)

// Interface Интерфейс пакета.
type Interface interface {
	// WebResource Регистрация маршрутов контроллера в веб-сервере приложения.
	kitTypesServer.WebResource

	// Webhook Адрес обратного вызова телеграм бота.
	Webhook(wr http.ResponseWriter, rq *http.Request)

	// Check Проверка данных пользователя, присланных из Mini App телеграм.
	Check(wr http.ResponseWriter, rq *http.Request)

	// Registration Регистрация обработчика аутентификации и сессий Mini App приложения.
	Registration(fn MiniAppAuthFunc)
}

// MiniAppAuthFunc Функция приложения для проверки пользователя Mini App и выдачи сессии.
// Если user не равен nil, подпись initData уже проверена контроллером: приложение обновляет
// справочник пользователей, проверяет доступ и создаёт сессию либо продлевает существующую сессию
// из req.AppToken (cookie или заголовок), если она принадлежит тому же пользователю телеграм.
// Если user равен nil, в req.AppToken передан существующий сессионный токен: приложение проверяет
// его и продлевает время жизни.
// При отсутствии доступа возвращается Errors().AccessDenied, при недействительной сессии —
// Errors().InvalidSession.
type MiniAppAuthFunc func(ctx context.Context, user *tbaTypes.User, req *MiniAppCheckRequest) (ret *MiniAppSession, err error)

// MiniAppCheckRequest Запрос проверки данных пользователя из Mini App телеграм.
type MiniAppCheckRequest struct {
	InitData string `json:"initData"` // Данные о пользователе телеграм, присланные сервером телеграм при открытии Mini App.
	AppToken string `json:"appToken"` // Токен сессии мини-приложения, полученный ранее.
	IP       string `json:"-"`        // IP-адрес клиента из middleware веб-сервера (не принимается из тела запроса).
}

// MiniAppCheckResponse Ответ проверки данных пользователя из Mini App телеграм.
type MiniAppCheckResponse struct {
	AppToken     string `json:"appToken"`     // Токен сессии мини-приложения телеграм.
	TelegramID   int64  `json:"telegramId"`   // Уникальный идентификатор пользователя телеграм.
	FirstName    string `json:"firstName"`    // Имя пользователя телеграм.
	LastName     string `json:"lastName"`     // Фамилия пользователя телеграм.
	Username     string `json:"username"`     // Псевдоним пользователя телеграм.
	LanguageCode string `json:"languageCode"` // Код языка пользователя телеграм.
}

// MiniAppSession Сессия мини-приложения, выданная приложением.
type MiniAppSession struct {
	Token        string        // Сессионный токен доступа.
	Lifetime     time.Duration // Время жизни сессии.
	TelegramID   int64         // Идентификатор пользователя телеграм.
	FirstName    string        // Имя пользователя.
	LastName     string        // Фамилия пользователя.
	Username     string        // Псевдоним пользователя.
	LanguageCode string        // Код языка пользователя.
}

// Объект сущности пакета.
type impl struct {
	cfg  kitModuleCfg.Interface                   // Конфигурация приложения.
	tbc  *kitModuleTgBot.TelegramBotConfiguration // Конфигурация телеграм бота.
	mux  sync.RWMutex                             // Защита обработчика аутентификации.
	auth MiniAppAuthFunc                          // Обработчик аутентификации и сессий Mini App приложения.
}

// Объект контроллера по умолчанию.
var (
	singleton Interface
	once      sync.Once
)
