package cfg

import (
	"errors"
	"os"
	"sync"
	"syscall"
	"testing"
	"time"
)

// Тестовый подписчик сигнала А.
func testSignalSubscriberA(os.Signal) {}

// Тестовый подписчик сигнала Б.
func testSignalSubscriberB(os.Signal) {}

func TestSignalSubscribeUnsubscribe(t *testing.T) {
	const (
		tplUnexpected    = "Неожиданная ошибка: %v."
		errHasBefore     = "SignalHasSubscribers() = true до подписки."
		errHasAfterSub   = "SignalHasSubscribers() = false после подписки."
		errDuplicate     = "Повторная подписка той же функции не вернула ошибку."
		errHasRemaining  = "SignalHasSubscribers() = false, пока остаётся второй подписчик."
		errHasAfterUnsub = "SignalHasSubscribers() = true после отписки."
		errNotFound      = "Отписка неподписанной функции не вернула ошибку."
		errNilSignal     = "Подписка на nil сигнал не вернула ошибку."
		errNilFunc       = "Подписка nil функции не вернула ошибку."
	)
	var (
		obj = &impl{}
		err error
	)
	if obj.SignalHasSubscribers(syscall.SIGHUP) {
		t.Fatal(errHasBefore)
	}
	if err = obj.SignalSubscribe(nil, testSignalSubscriberA); !errors.Is(err, Errors().SignalSubscribeUnsubscribeNilSignal.Anchor()) {
		t.Fatal(errNilSignal)
	}
	if err = obj.SignalSubscribe(syscall.SIGHUP, nil); !errors.Is(err, Errors().SignalSubscribeUnsubscribeNilFunction.Anchor()) {
		t.Fatal(errNilFunc)
	}
	if err = obj.SignalSubscribe(syscall.SIGHUP, testSignalSubscriberA); err != nil {
		t.Fatalf(tplUnexpected, err)
	}
	if err = obj.SignalSubscribe(syscall.SIGHUP, testSignalSubscriberB); err != nil {
		t.Fatalf(tplUnexpected, err)
	}
	if !obj.SignalHasSubscribers(syscall.SIGHUP) {
		t.Fatal(errHasAfterSub)
	}
	if err = obj.SignalSubscribe(syscall.SIGHUP, testSignalSubscriberA); !errors.Is(err, Errors().SignalAlreadySubscribedFunction.Anchor()) {
		t.Fatal(errDuplicate)
	}
	if err = obj.SignalUnsubscribe(syscall.SIGHUP, testSignalSubscriberA); err != nil {
		t.Fatalf(tplUnexpected, err)
	}
	if !obj.SignalHasSubscribers(syscall.SIGHUP) {
		t.Fatal(errHasRemaining)
	}
	if err = obj.SignalUnsubscribe(syscall.SIGHUP, testSignalSubscriberB); err != nil {
		t.Fatalf(tplUnexpected, err)
	}
	if obj.SignalHasSubscribers(syscall.SIGHUP) {
		t.Fatal(errHasAfterUnsub)
	}
	if err = obj.SignalUnsubscribe(syscall.SIGHUP, testSignalSubscriberA); !errors.Is(err, Errors().SignalSubscriptionNotFound.Anchor()) {
		t.Fatal(errNotFound)
	}
}

func TestSignalNotify(t *testing.T) {
	const (
		tplUnexpected = "SignalSubscribe() вернул ошибку: %v."
		errTimeout    = "Подписчик не получил сигнал за отведённое время."
		errWrongSig   = "Подписчик получил сигнал %v, ожидался %v."
		errPanicLost  = "Паника одного подписчика помешала вызову следующего."
	)
	var (
		obj      = &impl{}
		ess      = newEssence(obj)
		panicked = make(chan struct{})
		received = make(chan os.Signal, 1)
		fnPanic  SignalFn
		fnOK     SignalFn
		err      error
	)
	fnPanic = func(os.Signal) {
		close(panicked)
		panic("тестовая паника подписчика")
	}
	fnOK = func(sig os.Signal) {
		received <- sig
	}
	if err = obj.SignalSubscribe(syscall.SIGHUP, fnPanic); err != nil {
		t.Fatalf(tplUnexpected, err)
	}
	if err = obj.SignalSubscribe(syscall.SIGHUP, fnOK); err != nil {
		t.Fatalf(tplUnexpected, err)
	}
	ess.SignalNotify(nil)
	ess.SignalNotify(syscall.SIGTERM)
	ess.SignalNotify(syscall.SIGHUP)
	select {
	case <-panicked:
	case <-time.After(2 * time.Second):
		t.Fatal(errPanicLost)
	}
	select {
	case sig := <-received:
		if sig != syscall.SIGHUP {
			t.Fatalf(errWrongSig, sig, syscall.SIGHUP)
		}
	case <-time.After(2 * time.Second):
		t.Fatal(errTimeout)
	}
}

func TestSignalConcurrentSubscribeAndNotify(t *testing.T) {
	const tplUnexpected = "Неожиданная ошибка: %v."
	var (
		obj = &impl{}
		ess = newEssence(obj)
		wg  sync.WaitGroup
		n   int
		err error
	)
	if err = obj.SignalSubscribe(syscall.SIGHUP, testSignalSubscriberA); err != nil {
		t.Fatalf(tplUnexpected, err)
	}
	for n = 0; n < 32; n++ {
		wg.Add(3)
		go func() {
			defer wg.Done()
			_ = obj.SignalSubscribe(syscall.SIGHUP, testSignalSubscriberB)
		}()
		go func() {
			defer wg.Done()
			_ = obj.SignalUnsubscribe(syscall.SIGHUP, testSignalSubscriberB)
		}()
		go func() {
			defer wg.Done()
			ess.SignalNotify(syscall.SIGHUP)
			_ = obj.SignalHasSubscribers(syscall.SIGHUP)
		}()
	}
	wg.Wait()
}
