package tg_bot

import (
	tbaCfgBot "github.com/webnice/tba/v11/cfgbot"
	tbaTestUtil "github.com/webnice/tba/v11/testutil"
	tbaTypes "github.com/webnice/tba/v11/types"
	"testing"
)

// TestGetSingleton Повторный вызов Get возвращает один и тот же объект.
func TestGetSingleton(t *testing.T) {
	const tplSingleton = "Get() вернул разные экземпляры пакета."
	var (
		first  = Get()
		second = Get()
	)

	if first != second {
		t.Fatal(tplSingleton)
	}
}

// TestRegistrationOnSetup Вызов зарегистрированных функций настройки при создании диспетчера.
func TestRegistrationOnSetup(t *testing.T) {
	const (
		tplSetupCalls = "Registration: ожидался 1 вызов с готовым диспетчером, получено %d."
		tplNilFn      = "Registration(nil) не должен добавлять функцию в список."
	)
	const fixtureMe = `{"id":1,"is_bot":true,"first_name":"Бот","username":"testbot"}`
	var (
		mock  *tbaTestUtil.MockHTTPClient
		tbt   *impl
		calls int
		err   error
	)

	mock = tbaTestUtil.NewMockHTTPClient().QueueJSON(fixtureMe)
	tbt = New(tbaCfgBot.WithHTTPClient(mock)).(*impl)
	tbt.Registration(nil)
	if len(tbt.setup) != 0 {
		t.Fatal(tplNilFn)
	}
	tbt.Registration(func(b Interface) {
		if b.Handlers() != nil {
			calls++
		}
	})
	if err = tbt.Start(t.Context(), &Configuration{Token: "TOKEN", Webhook: "-"}); err != nil {
		t.Fatalf(tplSetupCalls, err)
	}
	if calls != 1 {
		t.Fatalf(tplSetupCalls, calls)
	}
}

// TestBusConsumer Передача обновления из шины данных в процесс бота.
func TestBusConsumer(t *testing.T) {
	const (
		tplKnown    = "KnownType() должен содержать один тип *types.Update."
		tplConsumer = "Consumer() вернул неожиданные данные или ошибки."
	)
	var (
		tbt  = New().(*impl)
		kwn  []any
		ret  []any
		errs []error
	)

	kwn = tbt.KnownType()
	if len(kwn) != 1 {
		t.Fatal(tplKnown)
	}
	if _, ok := kwn[0].(*tbaTypes.Update); !ok {
		t.Fatal(tplKnown)
	}
	ret, errs = tbt.Consumer(false, &tbaTypes.Update{UpdateID: 1})
	if ret != nil || errs != nil {
		t.Fatal(tplConsumer)
	}
	// Неизвестный тип события журналируется и не вызывает панику.
	ret, errs = tbt.Consumer(false, "unknown")
	if ret != nil || errs != nil {
		t.Fatal(tplConsumer)
	}
}
