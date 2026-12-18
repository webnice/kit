package tg_bot

import (
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	kitModuleCfg "github.com/webnice/kit/v5/module/cfg"
	kitModuleTgBot "github.com/webnice/kit/v5/module/tg_bot"
	kitTypes "github.com/webnice/kit/v5/types"
	tbaTypes "github.com/webnice/tba/v11/types"
)

// TestWebhook Приём webhook: проверка маркера и коды ответов.
func TestWebhook(t *testing.T) {
	const (
		token     = "webhook-secret-token"
		validBody = `{"update_id":55,"message":{"message_id":1,"date":1700000000,"chat":{"id":100,"type":"private"},"text":"ping"}}`
		tplCode   = "Код ответа: ожидался %d, получен %d."
	)
	var (
		wkc    *impl
		router *chi.Mux
		sum    [sha256.Size]byte
		req    *http.Request
		rec    *httptest.ResponseRecorder
	)

	wkc = &impl{
		cfg: kitModuleCfg.Get(),
		tbc: &kitModuleTgBot.TelegramBotConfiguration{
			TelegramBot: kitModuleTgBot.Configuration{Token: token},
		},
	}
	sub := &testUpdateConsumer{ch: make(chan struct{}, 1)}
	if err := kitModuleCfg.Get().Bus().Subscribe(sub); err != nil {
		t.Fatalf("подписка на шину: %v.", err)
	}
	defer func() { _ = kitModuleCfg.Get().Bus().Unsubscribe(sub) }()
	router = chi.NewRouter()
	router.Post("/api/v1.0/telegram/webhook/{token}", wkc.Webhook)
	sum = sha256.Sum256([]byte(token))
	// Неверный маркер — 405.
	req = httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/api/v1.0/telegram/webhook/bad", strings.NewReader(validBody))
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf(tplCode, http.StatusMethodNotAllowed, rec.Code)
	}
	// Верный маркер — 204.
	req = httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/api/v1.0/telegram/webhook/"+hex.EncodeToString(sum[:]), strings.NewReader(validBody))
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusNoContent {
		t.Fatalf(tplCode, http.StatusNoContent, rec.Code)
	}
	select {
	case <-sub.ch:
	case <-time.After(time.Second):
		t.Fatal("Обновление не доставлено из шины данных.")
	}
	// Битый JSON — 400.
	req = httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/api/v1.0/telegram/webhook/"+hex.EncodeToString(sum[:]), strings.NewReader("{bad"))
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf(tplCode, http.StatusBadRequest, rec.Code)
	}
}

// Тестовый потребитель обновлений шины данных.
type testUpdateConsumer struct {
	ch chan struct{}
}

// KnownType Типы получаемых обновлений.
func (c *testUpdateConsumer) KnownType() (ret []any) {
	return []any{new(tbaTypes.Update)}
}

// Consumer Получение обновления из шины данных.
func (c *testUpdateConsumer) Consumer(_ bool, data any) (ret []any, errs []error) {
	if _, ok := data.(*tbaTypes.Update); ok {
		c.ch <- struct{}{}
	}

	return
}

var _ kitTypes.Databuser = (*testUpdateConsumer)(nil)
