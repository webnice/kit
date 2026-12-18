package tg_bot

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"hash"
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"strings"
	"testing"
	"time"

	kitModuleCfg "github.com/webnice/kit/v5/module/cfg"
	kitModuleTgBot "github.com/webnice/kit/v5/module/tg_bot"
	tbaTypes "github.com/webnice/tba/v11/types"
)

// Подпись тестовых данных Mini App по алгоритму Telegram.
func signTestInitData(token string, values url.Values) (ret string) {
	var (
		pairs  []string
		key    string
		list   []string
		secret []byte
		h      hash.Hash
	)

	for key, list = range values {
		if key != "hash" && len(list) > 0 {
			pairs = append(pairs, key+"="+list[0])
		}
	}
	slices.Sort(pairs)
	h = hmac.New(sha256.New, []byte("WebAppData"))
	_, _ = h.Write([]byte(token))
	secret = h.Sum(nil)
	h = hmac.New(sha256.New, secret)
	_, _ = h.Write([]byte(strings.Join(pairs, "\n")))
	values.Set("hash", hex.EncodeToString(h.Sum(nil)))

	return values.Encode()
}

// TestCheckInitData Проверка валидного initData, выдача сессии и cookie.
func TestCheckInitData(t *testing.T) {
	const (
		botToken   = "123456:ABC-def"
		tplCode    = "Код ответа: ожидался %d, получен %d (%s)."
		tplToken   = "AppToken в ответе: ожидался %q, получен %q."
		tplCookie  = "Cookie %s не установлена или не HttpOnly."
		tplHookArg = "Обработчик получил user=%v, ожидался id=42."
	)
	var (
		wkc     *impl
		reqBody []byte
		req     *http.Request
		rec     *httptest.ResponseRecorder
		rsp     MiniAppCheckResponse
		called  int
		err     error
	)

	wkc = &impl{
		cfg: kitModuleCfg.Get(),
		tbc: &kitModuleTgBot.TelegramBotConfiguration{
			TelegramBot: kitModuleTgBot.Configuration{Token: botToken},
		},
	}
	wkc.Registration(func(_ context.Context, user *tbaTypes.User, _ *MiniAppCheckRequest) (*MiniAppSession, error) {
		called++
		if user == nil || user.ID != 42 {
			t.Errorf(tplHookArg, user)
		}

		return &MiniAppSession{
			Token:      "session-token-1",
			Lifetime:   time.Hour,
			TelegramID: user.ID,
			FirstName:  user.FirstName,
		}, nil
	})
	values := url.Values{
		"auth_date": {"1700000000"},
		"user":      {`{"id":42,"is_bot":false,"first_name":"Иван"}`},
	}
	reqBody = []byte(`{"initData":` + jsonString(signTestInitData(botToken, values)) + `}`)
	req = newJSONRequest(t, string(reqBody))
	rec = httptest.NewRecorder()
	wkc.Check(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf(tplCode, http.StatusOK, rec.Code, rec.Body.String())
	}
	if err = json.Unmarshal(rec.Body.Bytes(), &rsp); err != nil {
		t.Fatalf(tplCode, http.StatusOK, rec.Code, err)
	}
	if rsp.AppToken != "session-token-1" || rsp.TelegramID != 42 {
		t.Fatalf(tplToken, "session-token-1", rsp.AppToken)
	}
	cookies := rec.Result().Cookies()
	if len(cookies) != 1 || cookies[0].Name != TokenCookieName || !cookies[0].HttpOnly {
		t.Fatalf(tplCookie, TokenCookieName)
	}
	if called != 1 {
		t.Fatalf(tplHookArg, called)
	}
}

// TestCheckInvalidInitData Отклонение подделанного initData и запрета доступа.
func TestCheckInvalidInitData(t *testing.T) {
	const (
		botToken  = "123456:ABC-def"
		tplCode   = "Код ответа: ожидался %d, получен %d."
		tplCalled = "Обработчик не должен вызываться при неверной подписи."
	)
	var (
		wkc    *impl
		req    *http.Request
		rec    *httptest.ResponseRecorder
		called bool
	)

	wkc = &impl{
		cfg: kitModuleCfg.Get(),
		tbc: &kitModuleTgBot.TelegramBotConfiguration{
			TelegramBot: kitModuleTgBot.Configuration{Token: botToken},
		},
	}
	wkc.Registration(func(_ context.Context, _ *tbaTypes.User, _ *MiniAppCheckRequest) (*MiniAppSession, error) {
		called = true

		return nil, Errors().AccessDenied.Bind()
	})
	// Подделанная подпись.
	req = newJSONRequest(t, `{"initData":"user=%7B%22id%22%3A42%7D&hash=00"}`)
	rec = httptest.NewRecorder()
	wkc.Check(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf(tplCode, http.StatusUnauthorized, rec.Code)
	}
	if called {
		t.Fatal(tplCalled)
	}
	// Верная подпись, но приложение запрещает доступ.
	values := url.Values{
		"auth_date": {"1700000000"},
		"user":      {`{"id":42,"is_bot":false,"first_name":"Иван"}`},
	}
	req = newJSONRequest(t, `{"initData":`+jsonString(signTestInitData(botToken, values))+`}`)
	rec = httptest.NewRecorder()
	wkc.Check(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf(tplCode, http.StatusForbidden, rec.Code)
	}
}

// TestCheckAppToken Проверка существующей сессии по appToken.
func TestCheckAppToken(t *testing.T) {
	const (
		tplCode  = "Код ответа: ожидался %d, получен %d."
		tplToken = "В обработчик передан токен %q, ожидался %q."
	)
	var (
		wkc *impl
		req *http.Request
		rec *httptest.ResponseRecorder
	)

	wkc = &impl{cfg: kitModuleCfg.Get(), tbc: new(kitModuleTgBot.TelegramBotConfiguration)}
	wkc.Registration(func(_ context.Context, user *tbaTypes.User, req *MiniAppCheckRequest) (*MiniAppSession, error) {
		if user != nil {
			t.Error("user должен быть nil при проверке appToken.")
		}
		if req.AppToken != "existing-token" {
			t.Fatalf(tplToken, req.AppToken, "existing-token")
		}

		return &MiniAppSession{Token: "existing-token", Lifetime: time.Hour, TelegramID: 7}, nil
	})
	req = newJSONRequest(t, `{"appToken":"existing-token"}`)
	rec = httptest.NewRecorder()
	wkc.Check(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf(tplCode, http.StatusOK, rec.Code)
	}
	// Пустой запрос без initData и appToken.
	req = newJSONRequest(t, `{}`)
	rec = httptest.NewRecorder()
	wkc.Check(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf(tplCode, http.StatusUnauthorized, rec.Code)
	}
}

// Формирование JSON-запроса с обязательным заголовком Content-Type.
func newJSONRequest(t *testing.T, body string) (ret *http.Request) {
	t.Helper()
	ret = httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/api/v1.0/telegram/appdata/check", strings.NewReader(body))
	ret.Header.Set("Content-Type", "application/json")

	return
}

// Кодирование строки в JSON-литерал.
func jsonString(s string) (ret string) {
	data, _ := json.Marshal(s)

	return string(data)
}

// TestSingletonRegistration Обработчик регистрируется на том же экземпляре контроллера, который зарегистрирован в init.
func TestSingletonRegistration(t *testing.T) {
	const (
		tplSingleton = "Get() вернул разные экземпляры контроллера."
		tplAuth      = "Обработчик аутентификации не установлен на синглтоне контроллера."
	)
	var (
		first  = Get()
		second = Get()
	)

	if first != second {
		t.Fatal(tplSingleton)
	}
	Registration(func(context.Context, *tbaTypes.User, *MiniAppCheckRequest) (*MiniAppSession, error) {
		return nil, nil
	})
	if first.(*impl).authFunc() == nil {
		t.Fatal(tplAuth)
	}
}
