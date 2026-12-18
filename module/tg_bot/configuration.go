package tg_bot

import tbaCfgBot "github.com/webnice/tba/v11/cfgbot"

// Configuration Конфигурация телеграм бота.
type Configuration = tbaCfgBot.Configuration

// TelegramBotConfiguration Конфигурация телеграм бота в составе конфигурации приложения.
type TelegramBotConfiguration struct {
	// TelegramBot Настройки телеграм бота.
	TelegramBot Configuration `yaml:"TelegramBot"`
}
