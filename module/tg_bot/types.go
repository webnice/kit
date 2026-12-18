package tg_bot

import (
	"sync"

	kitModuleCfg "github.com/webnice/kit/v5/module/cfg"
	kitTypes "github.com/webnice/kit/v5/types"
	tbaCfgBot "github.com/webnice/tba/v11/cfgbot"
)

// Константы сообщений пакета.
const (
	tplBusUnknownEvent = "Не обработанное событие шины данных: %v."
)

// Interface Интерфейс пакета.
type Interface interface {
	// Interface Жизненный цикл и диспетчер событий телеграм бота.
	tbaCfgBot.Interface

	// Databuser Встраивание интерфейса шины данных приложения.
	kitTypes.Databuser

	// BusSubscribe Подписка на сообщения из шины данных приложения.
	BusSubscribe()

	// BusUnsubscribe Отписка от сообщений из шины данных приложения.
	BusUnsubscribe()

	// Registration Регистрация функции настройки бота.
	// Функция вызывается при запуске бота после создания диспетчера событий,
	// до начала приёма обновлений.
	Registration(fn func(Interface))
}

// Объект сущности пакета.
type impl struct {
	tbaCfgBot.Interface
	cfg   kitModuleCfg.Interface // Интерфейс конфигурации приложения.
	mux   sync.RWMutex           // Защита списка функций регистрации.
	setup []func(Interface)      // Функции настройки бота при запуске.
}

// Объект пакета по умолчанию.
var (
	singleton Interface
	once      sync.Once
)
