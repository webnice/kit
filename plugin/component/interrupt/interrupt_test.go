package interrupt

import (
	"os"
	"syscall"
	"testing"
	"time"

	kitModuleCfg "github.com/webnice/kit/v5/module/cfg"
	kitTypes "github.com/webnice/kit/v5/types"
)

// Тестовый gist конфигурации.
type fakeGist struct {
	kitModuleCfg.Essence
	exitCalled bool
	notified   chan os.Signal
}

func (g *fakeGist) RunlevelExitAsync() { g.exitCalled = true }

func (g *fakeGist) SignalNotify(sig os.Signal) { g.notified <- sig }

// Тестовый логгер.
type fakeLogger struct {
	kitTypes.Logger
}

func (fakeLogger) Alertf(string, ...any)  {}
func (fakeLogger) Noticef(string, ...any) {}

// Тестовая конфигурация приложения.
type fakeCfg struct {
	kitModuleCfg.Interface
	gist   *fakeGist
	hasSub bool
}

func (c *fakeCfg) Gist() kitModuleCfg.Essence          { return c.gist }
func (c *fakeCfg) SignalHasSubscribers(os.Signal) bool { return c.hasSub }
func (c *fakeCfg) Log() kitTypes.Logger                { return fakeLogger{} }

func TestOnSignalDefaultExit(t *testing.T) {
	const (
		errExitNotCalled = "Без подписчиков SIGHUP приложение должно завершаться по SIGHUP."
		errNotifyCalled  = "Без подписчиков SIGHUP сигнал не должен передаваться в cfg."
	)
	var (
		gist = &fakeGist{notified: make(chan os.Signal, 1)}
		cfg  = &fakeCfg{gist: gist, hasSub: false}
		ipt  = new(impl)
	)
	ipt.onSignal(cfg, syscall.SIGHUP)
	if !gist.exitCalled {
		t.Fatal(errExitNotCalled)
	}
	select {
	case <-gist.notified:
		t.Fatal(errNotifyCalled)
	default:
	}
}

func TestOnSignalSIGHUPToCfg(t *testing.T) {
	const (
		errExitCalled    = "При наличии подписчика SIGHUP приложение не должно завершаться."
		errNotifyTimeout = "Сигнал SIGHUP не передан в cfg за отведённое время."
	)
	var (
		gist = &fakeGist{notified: make(chan os.Signal, 1)}
		cfg  = &fakeCfg{gist: gist, hasSub: true}
		ipt  = new(impl)
	)
	ipt.onSignal(cfg, syscall.SIGHUP)
	if gist.exitCalled {
		t.Fatal(errExitCalled)
	}
	select {
	case sig := <-gist.notified:
		if sig != syscall.SIGHUP {
			t.Fatalf("В cfg передан сигнал %v, ожидался %v.", sig, syscall.SIGHUP)
		}
	case <-time.After(time.Second):
		t.Fatal(errNotifyTimeout)
	}
}
