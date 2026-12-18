package tg_bot

import (
	"context"
	"time"

	kitModuleCfg "github.com/webnice/kit/v5/module/cfg"
	kitModuleCfgReg "github.com/webnice/kit/v5/module/cfg/reg"
	kitModuleTgBot "github.com/webnice/kit/v5/module/tg_bot"
	kitTypes "github.com/webnice/kit/v5/types"
)

const (
	errConfigRegistration = "ошибка регистрации конфигурации телеграм бота"
)

// Объект сущности пакета.
type impl struct {
	cfg    kitModuleCfg.Interface                   // Конфигурация приложения.
	ctx    context.Context                          // Контекст фоновых процессов бота.
	cfn    context.CancelFunc                       // Функция отмены контекста.
	tbt    kitModuleTgBot.Interface                 // Объект телеграм бота.
	botCfg *kitModuleTgBot.TelegramBotConfiguration // Конфигурация телеграм бота.
}

// Регистрация компоненты в приложении.
func init() { kitModuleCfgReg.Registration(newComponent()) }

// Конструктор объекта компоненты.
func newComponent() kitTypes.Component {
	var tbc = &impl{
		cfg:    kitModuleCfg.Get(),
		tbt:    kitModuleTgBot.Get(),
		botCfg: new(kitModuleTgBot.TelegramBotConfiguration),
	}

	// Регистрация конфигурации телеграм бота.
	if !tbc.cfg.Gist().ConfigurationRegistration(tbc.botCfg) {
		tbc.log().Error(errConfigRegistration)
	}

	return tbc
}

// Ссылка на менеджер логирования.
func (tbc *impl) log() kitTypes.Logger { return tbc.cfg.Log() }

// Preferences Возвращает настройки компоненты.
func (tbc *impl) Preferences() kitTypes.ComponentPreferences {
	const (
		cBootstrap = "(?mi)/component/bootstrap$"
		cDaemon    = "(?mi)/component/daemon$"
		cServer    = "(?mi)/plugin/component/server$"
	)
	return kitTypes.ComponentPreferences{
		After:           []string{cBootstrap, cDaemon, cServer},
		Runlevel:        200,
		InitiateTimeout: time.Second * 150,
	}
}

// Initiate Инициализация компоненты и подготовка компоненты к запуску.
func (tbc *impl) Initiate() (err error) { return }

// Do Выполнение компоненты приложения.
func (tbc *impl) Do() (levelDone bool, levelExit bool, err error) {
	const onlyCommand = "daemon"

	// Работа компоненты только при выполнении команды daemon.
	if tbc.cfg.Command() != onlyCommand {
		return
	}
	tbc.tbt.BusSubscribe() // Подписка потребителя шины данных.
	tbc.ctx, tbc.cfn = context.WithCancel(context.Background())
	// Инициализация и запуск телеграм бота.
	if err = tbc.tbt.Start(tbc.ctx, &tbc.botCfg.TelegramBot); err != nil {
		tbc.ctx = nil
		tbc.cfn()
		levelExit = true
		return
	}

	return
}

// Finalize Вызывается перед завершением компоненты и приложения в целом.
func (tbc *impl) Finalize() (err error) {
	const onlyCommand = "daemon"

	// Работа компоненты только при выполнении команды daemon.
	if tbc.cfg.Command() != onlyCommand {
		return
	}
	// Корректное завершение работы телеграм бота при переходе между приватными и облачными серверами телеграм.
	if err = tbc.tbt.LogOut(); err != nil {
		tbc.log().Warning(err.Error())
		err = nil
	}
	tbc.tbt.BusUnsubscribe() // Отписка потребителя шины данных.
	if tbc.ctx != nil {
		tbc.cfn()
	}

	return
}
