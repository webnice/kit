package tg_bot

import (
	kitModuleAns "github.com/webnice/kit/v5/module/ans"
	kitModuleCfg "github.com/webnice/kit/v5/module/cfg"
	kitModuleTgBot "github.com/webnice/kit/v5/module/tg_bot"
	kitTypes "github.com/webnice/kit/v5/types"
)

// Регистрация ресурса в конфигурации приложения.
func init() { kitModuleCfg.Get().Server().Web().Reg(Get()) }

// Get Получение объекта контроллера телеграм бота.
func Get() (ret Interface) {
	once.Do(func() {
		singleton = newController()
	})

	return singleton
}

// Конструктор объекта сущности пакета.
func newController() Interface {
	var wkc = &impl{
		cfg: kitModuleCfg.Get(),
	}

	return wkc
}

// Registration Регистрация обработчика аутентификации и сессий Mini App приложения.
func Registration(fn MiniAppAuthFunc) {
	Get().Registration(fn)
}

// Registration Регистрация обработчика аутентификации и сессий Mini App приложения.
func (wkc *impl) Registration(fn MiniAppAuthFunc) {
	wkc.mux.Lock()
	defer wkc.mux.Unlock()
	wkc.auth = fn
}

// Обработчик аутентификации Mini App приложения.
func (wkc *impl) authFunc() (ret MiniAppAuthFunc) {
	wkc.mux.RLock()
	defer wkc.mux.RUnlock()

	return wkc.auth
}

// Ссылка на менеджер логирования.
func (wkc *impl) log() kitTypes.Logger { return wkc.cfg.Log() }

// Интерфейс библиотеки функций работы с HTTP запросами и ответами.
func (wkc *impl) ans() kitModuleAns.Interface { return kitModuleCfg.Get().Answer() }

// Загрузка конфигурации телеграм бота.
func (wkc *impl) lazyTelegramBotConfiguration() (ret *kitModuleTgBot.TelegramBotConfiguration) {
	const errConfiguration = "Загрузка конфигурации телеграм бота прервана ошибкой: %s."
	var err error

	if wkc.tbc == nil {
		wkc.tbc = new(kitModuleTgBot.TelegramBotConfiguration)
		if err = wkc.cfg.ConfigurationCopyByObject(wkc.tbc); err != nil {
			wkc.log().Criticalf(errConfiguration, err)
		}
	}
	ret = wkc.tbc

	return
}
