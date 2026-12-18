package tg_bot

import (
	"slices"

	kitModuleCfg "github.com/webnice/kit/v5/module/cfg"
	tbaCfgBot "github.com/webnice/tba/v11/cfgbot"
	tbaHandlers "github.com/webnice/tba/v11/handlers"
	tbaTypes "github.com/webnice/tba/v11/types"
)

// Get Получение объекта сущности пакета, возвращается интерфейс пакета.
func Get() (ret Interface) {
	once.Do(func() {
		singleton = New()
	})

	return singleton
}

// New Конструктор объекта сущности пакета, возвращается интерфейс пакета.
func New(opt ...tbaCfgBot.Option) (ret Interface) {
	var (
		cfg  kitModuleCfg.Interface
		tbt  *impl
		opts []tbaCfgBot.Option
	)

	cfg = kitModuleCfg.Get()
	tbt = &impl{cfg: cfg}
	opts = []tbaCfgBot.Option{
		tbaCfgBot.WithLogger(cfg.Log()),
		tbaCfgBot.WithSetup(tbt.onSetup),
	}
	opts = append(opts, opt...)
	tbt.Interface = tbaCfgBot.New(opts...)

	return tbt
}

// Registration Регистрация функции настройки бота.
func (tbt *impl) Registration(fn func(Interface)) {
	if fn == nil {
		return
	}
	tbt.mux.Lock()
	defer tbt.mux.Unlock()
	tbt.setup = append(tbt.setup, fn)
}

// Вызов зарегистрированных функций настройки при создании диспетчера событий.
func (tbt *impl) onSetup(_ *tbaHandlers.Handlers) {
	var (
		fns []func(Interface)
		fn  func(Interface)
		n   int
	)

	tbt.mux.RLock()
	fns = slices.Clone(tbt.setup)
	tbt.mux.RUnlock()
	for n = range fns {
		fn = fns[n]
		fn(tbt)
	}
}

// BusSubscribe Подписка на сообщения из шины данных приложения.
func (tbt *impl) BusSubscribe() {
	var err error

	if err = tbt.cfg.Bus().Subscribe(tbt); err != nil {
		tbt.cfg.Gist().ErrorAppend(err)
	}
}

// BusUnsubscribe Отписка от сообщений из шины данных приложения.
func (tbt *impl) BusUnsubscribe() {
	var err error

	if err = tbt.cfg.Bus().Unsubscribe(tbt); err != nil {
		tbt.cfg.Gist().ErrorAppend(err)
	}
}

// KnownType Функция вызывается один раз, при регистрации подписчика в шине данных и должна вернуть срез структур
// данных, которые готов получать подписчик.
func (tbt *impl) KnownType() (ret []any) {
	return []any{
		new(tbaTypes.Update),
	}
}

// Consumer Функция получения данных из шины данных.
func (tbt *impl) Consumer(_ bool, data any) (ret []any, errs []error) {
	switch d := data.(type) {
	// Новое обновление от сервера телеграм.
	case *tbaTypes.Update:
		tbt.Process(d)
	// Неожиданные данные.
	default:
		tbt.cfg.Log().Warningf(tplBusUnknownEvent, d)
	}

	return
}
