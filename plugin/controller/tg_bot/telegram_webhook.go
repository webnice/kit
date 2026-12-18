package tg_bot

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"hash"
	"net/http"
	"strings"

	"github.com/webnice/dic"
	tbaTypes "github.com/webnice/tba/v11/types"

	"github.com/go-chi/chi/v5"
)

// Webhook Адрес обратного вызова телеграм бота.
// POST /api/v1.0/telegram/webhook/{token}
func (wkc *impl) Webhook(wr http.ResponseWriter, rq *http.Request) {
	const (
		errJson = "Декодирование данных обратного вызова прервано ошибкой: %s."
		errBus  = "Отправка сообщения в шину данных прервана ошибкой: %s."
	)
	var (
		err          error
		sum          hash.Hash
		tokenSha256  string
		tokenRequest string
		msg          *tbaTypes.Update
	)

	// Получение данных запроса.
	tokenRequest = chi.URLParam(rq, keyToken)
	// Проверка доступа к ресурсу.
	sum = sha256.New()
	_, _ = sum.Write([]byte(wkc.lazyTelegramBotConfiguration().TelegramBot.Token))
	tokenSha256 = fmt.Sprintf("%x", sum.Sum(nil))
	if !strings.EqualFold(tokenSha256, tokenRequest) {
		wkc.ans().Status(wr, dic.Status().MethodNotAllowed)
		return
	}
	// Загрузка данных.
	msg = new(tbaTypes.Update)
	if err = json.NewDecoder(rq.Body).Decode(msg); err != nil {
		err = fmt.Errorf(errJson, err)
		wkc.ans().NewRestError(dic.Status().BadRequest, err).Json(wr)
		return
	}
	// Отправка полученного сообщения в шину данных.
	if err = wkc.cfg.Bus().PublishAsync(msg); err != nil {
		err = fmt.Errorf(errBus, err)
		wkc.ans().InternalServerError(wr, err)
		return
	}
	wkc.ans().NoContent(wr)
}
