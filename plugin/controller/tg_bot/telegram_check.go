package tg_bot

import (
	"errors"
	"net"
	"net/http"
	"strings"
	"time"

	"github.com/webnice/dic"
	tbaBot "github.com/webnice/tba/v11/bot"
	tbaTypes "github.com/webnice/tba/v11/types"
)

// Check Проверка данных пользователя, присланных из Mini App телеграм.
// https://core.telegram.org/bots/webapps#validating-data-received-via-the-web-app
// POST /api/v1.0/telegram/appdata/check
func (wkc *impl) Check(wr http.ResponseWriter, rq *http.Request) {
	const (
		errTokenCreate = "Создание сессии мини-приложения прервано ошибкой: %s."
		errTokenUpdate = "Обновление сессии мини-приложения прервано ошибкой: %s."
	)
	var (
		err     error
		req     *MiniAppCheckRequest
		rsp     *MiniAppCheckResponse
		session *MiniAppSession
		user    *tbaTypes.User
		auth    MiniAppAuthFunc
		ip      net.IP
		ok      bool
	)

	req = new(MiniAppCheckRequest)
	if err = wkc.ans().RqLoad(wr, rq, req); err != nil {
		return
	}
	if auth = wkc.authFunc(); auth == nil {
		wkc.ans().InternalServerError(wr, Errors().AuthNotConfigured.Bind())
		return
	}
	if req.AppToken == "" {
		req.AppToken = extractToken(rq)
	}
	if ip = wkc.cfg.Server().Web().Lib().Middleware().IpGetFromContext(rq); ip != nil {
		req.IP = ip.String()
	}
	if req.InitData != "" {
		// Проверка подлинности данных, полученных от сервера телеграм.
		if ok, err = tbaBot.ValidateWebAppData(wkc.lazyTelegramBotConfiguration().TelegramBot.Token, req.InitData); err != nil || !ok {
			wkc.ans().NewRestError(dic.Status().Unauthorized, Errors().InvalidInitData.Bind()).Json(wr)
			return
		}
		if user, err = tbaBot.WebAppUser(req.InitData); err != nil {
			wkc.ans().NewRestError(dic.Status().Unauthorized, Errors().InvalidInitData.Bind()).Json(wr)
			return
		}
		session, err = auth(rq.Context(), user, req)
		if err != nil {
			wkc.log().Debugf(errTokenCreate, err)
			wkc.writeAuthError(wr, err)
			return
		}
	} else {
		// Проверка существующей сессии по токену из тела запроса, заголовка или cookie.
		if req.AppToken == "" {
			wkc.ans().NewRestError(dic.Status().Unauthorized, Errors().InvalidSession.Bind()).Json(wr)
			return
		}
		session, err = auth(rq.Context(), nil, req)
		if err != nil {
			wkc.log().Debugf(errTokenUpdate, err)
			wkc.writeAuthError(wr, err)
			return
		}
	}
	if session == nil || session.Token == "" {
		wkc.ans().NewRestError(dic.Status().Unauthorized, Errors().InvalidSession.Bind()).Json(wr)
		return
	}
	setTokenCookie(wr, session.Token, session.Lifetime)
	rsp = &MiniAppCheckResponse{
		AppToken:     session.Token,
		TelegramID:   session.TelegramID,
		FirstName:    session.FirstName,
		LastName:     session.LastName,
		Username:     session.Username,
		LanguageCode: session.LanguageCode,
	}
	wkc.ans().Json(wr, dic.Status().Ok, rsp)
}

// Отправка ошибки аутентификации с соответствующим HTTP-статусом.
func (wkc *impl) writeAuthError(wr http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, Errors().AccessDenied.Anchor()):
		wkc.ans().NewRestError(dic.Status().Forbidden, err).Json(wr)
	case errors.Is(err, Errors().InvalidSession.Anchor()):
		wkc.ans().NewRestError(dic.Status().Unauthorized, err).Json(wr)
	default:
		wkc.ans().InternalServerError(wr, err)
	}
}

// Извлечение токена сессии из заголовка или cookie запроса.
func extractToken(rq *http.Request) (ret string) {
	var (
		raw string
		ck  *http.Cookie
		err error
	)

	if raw = strings.TrimSpace(rq.Header.Get(TokenHeaderName)); raw != "" {
		if after, found := strings.CutPrefix(raw, TokenHeaderPrefix); found {
			raw = strings.TrimSpace(after)
		}

		return raw
	}
	if ck, err = rq.Cookie(TokenCookieName); err == nil {
		ret = ck.Value
	}

	return
}

// Установка HttpOnly cookie с сессионным токеном мини-приложения.
func setTokenCookie(wr http.ResponseWriter, token string, lifetime time.Duration) {
	if lifetime <= 0 {
		lifetime = time.Hour * 24 * 30
	}
	http.SetCookie(wr, &http.Cookie{
		Name:     TokenCookieName,
		Value:    token,
		Path:     "/",
		Expires:  time.Now().Add(lifetime),
		MaxAge:   int(lifetime.Seconds()),
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	})
}
