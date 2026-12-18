package tg_bot

import (
	"github.com/webnice/dic"
	kitTypesServer "github.com/webnice/kit/v5/types/server"
)

// Resource Реализация интерфейса WebResource.
func (wkc *impl) Resource(_ *kitTypesServer.WebConfiguration) *kitTypesServer.Web {
	const (
		urnPath     = "/api/v1.0"
		urnWebhook  = "/telegram/webhook/{token}"
		urnAppCheck = "/telegram/appdata/check"
	)
	return &kitTypesServer.Web{
		Middleware: []kitTypesServer.WebMiddlewareFn{},
		Path:       urnPath,
		Controller: []kitTypesServer.WebController{
			// Адрес обратного вызова телеграм бота.
			// POST /api/v1.0/telegram/webhook/{token}
			{Path: urnWebhook, Method: []dic.IMethod{dic.Method().Post}, Controller: wkc.Webhook},
			// Проверка данных пользователя, присланных из Mini App телеграм.
			// POST /api/v1.0/telegram/appdata/check
			{Path: urnAppCheck, Method: []dic.IMethod{dic.Method().Post}, Controller: wkc.Check},
		},
	}
}
